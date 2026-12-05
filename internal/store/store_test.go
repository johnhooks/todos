package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func TestPath(t *testing.T) {
	tests := []struct {
		name  string
		home  string
		envDB string
		want  string
	}{
		{name: "default under home", home: "/home/test", want: "/home/test/.local/share/todos/todos.db"},
		{name: "TODOS_DB overrides", home: "/home/test", envDB: "/tmp/x/test.db", want: "/tmp/x/test.db"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", tt.home)
			t.Setenv("TODOS_DB", tt.envDB)
			got, err := Path()
			if err != nil {
				t.Fatalf("Path() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Path() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOpenCreatesFileAndDirectories(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "a", "b", "todos.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer s.Close()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("database file not created: %v", err)
	}
}

func TestOpenSetsPragmasOnEveryConnection(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	ctx := context.Background()

	// Hold one connection so the pool has to open a second.
	held, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	tests := []struct {
		pragma string
		want   string
	}{
		{pragma: "journal_mode", want: "wal"},
		{pragma: "foreign_keys", want: "1"},
		{pragma: "busy_timeout", want: "5000"},
	}
	for _, tt := range tests {
		t.Run(tt.pragma, func(t *testing.T) {
			var got string
			if err := conn.QueryRowContext(ctx, "PRAGMA "+tt.pragma).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("PRAGMA %s = %q, want %q", tt.pragma, got, tt.want)
			}
		})
	}
}

func userVersion(t *testing.T, s *Store) int {
	t.Helper()
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// latestVersion is the number of the newest embedded migration.
func latestVersion(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	v, err := strconv.Atoi(strings.SplitN(entries[len(entries)-1].Name(), "_", 2)[0])
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestMigrationLeavingBrokenReference(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	initial, err := os.ReadFile("migrations/0001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}
	steps := fstest.MapFS{
		"0001_initial.sql": {Data: initial},
		"0002_broken.sql":  {Data: []byte(`INSERT INTO comments (issue_id, body, created_at) VALUES (999, 'x', '2026-10-14T09:00:00Z');`)},
	}
	if _, err := open(ctx, path, steps); err == nil {
		t.Fatal("open() succeeded with a migration that breaks a foreign key")
	}

	s, err := open(ctx, path, fstest.MapFS{"0001_initial.sql": {Data: initial}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if v := userVersion(t, s); v != 1 {
		t.Errorf("user_version = %d, want 1", v)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM comments`); n != 0 {
		t.Errorf("comments = %d, want the broken insert rolled back", n)
	}
	var on int
	if err := s.db.QueryRow(`PRAGMA foreign_keys`).Scan(&on); err != nil || on != 1 {
		t.Errorf("foreign_keys = %d, %v; want them back on", on, err)
	}
}

func TestOpenRefusesNewerDatabase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	newer := strconv.Itoa(latestVersion(t) + 1)
	if _, err := s.db.Exec("PRAGMA user_version = " + newer); err != nil {
		t.Fatal(err)
	}
	s.Close()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	_, err = Open(ctx, path)
	if err == nil {
		t.Fatal("Open() succeeded on a newer database")
	}
	code, msg := errs.Public(err)
	if code != errs.UpgradeNeeded {
		t.Errorf("code = %q, want upgrade_needed", code)
	}
	if !strings.Contains(msg, newer) || !strings.Contains(msg, strconv.Itoa(latestVersion(t))) {
		t.Errorf("error %q does not name both versions", msg)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("Open() modified a database it refused")
	}
}

// Every command opens the store in its own process, so Open must wait for a
// lock another process holds rather than fail at once.
func TestOpenWaitsForALockedDatabase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()

	// A rollback-journal exclusive lock blocks readers too, which WAL would not.
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, q := range []string{"PRAGMA journal_mode = DELETE", "BEGIN EXCLUSIVE"} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	released := make(chan error, 1)
	time.AfterFunc(200*time.Millisecond, func() {
		_, err := conn.ExecContext(ctx, "COMMIT")
		released <- err
	})

	s, err = Open(ctx, path)
	if err != nil {
		t.Fatalf("Open() while another connection held the lock: %v", err)
	}
	s.Close()
	if err := <-released; err != nil {
		t.Fatalf("COMMIT: %v", err)
	}
}

// testSteps returns the first n of three migrations written for the runner's
// tests: a table of notes, a column added to it, and an index on that column.
func testSteps(n int) fstest.MapFS {
	all := []string{
		`CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT NOT NULL);`,
		`ALTER TABLE notes ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0;`,
		`CREATE INDEX notes_pinned ON notes(pinned);`,
	}
	steps := fstest.MapFS{}
	for i, sql := range all[:n] {
		steps[fmt.Sprintf("%04d_step.sql", i+1)] = &fstest.MapFile{Data: []byte(sql)}
	}
	return steps
}

func TestUpgradeKeepsData(t *testing.T) {
	t.Parallel()
	ctx := quiet()
	path := filepath.Join(t.TempDir(), "todos.db")
	s, err := open(ctx, path, testSteps(1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO notes (body) VALUES ('still here')`); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, err = open(ctx, path, testSteps(2))
	if err != nil {
		t.Fatalf("upgrade open() error = %v", err)
	}
	defer s.Close()
	if v := userVersion(t, s); v != 2 {
		t.Errorf("user_version = %d, want 2", v)
	}
	var body string
	var pinned int
	if err := s.db.QueryRowContext(ctx, `SELECT body, pinned FROM notes`).Scan(&body, &pinned); err != nil || body != "still here" || pinned != 0 {
		t.Errorf("note after upgrade = %q, pinned %d, %v; want it kept, not pinned", body, pinned, err)
	}
}

// TestOlderDatabase upgrades a database built from 0001 alone through the
// real migrations, so a step that rebuilds a table must keep its rows.
func TestOlderDatabase(t *testing.T) {
	t.Parallel()
	ctx := quiet()
	path := filepath.Join(t.TempDir(), "todos.db")
	initial, err := os.ReadFile("migrations/0001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}
	s, err := open(ctx, path, fstest.MapFS{"0001_initial.sql": {Data: initial}})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO projects (name, name_key, created_at, updated_at) VALUES ('Billing', 'billing', '2026-10-14T09:00:00Z', '2026-10-14T09:00:00Z')`,
		`INSERT INTO issues (title, created_at, updated_at) VALUES ('Parent', '2026-10-14T09:00:00Z', '2026-10-14T09:00:00Z')`,
		`INSERT INTO issues (parent_id, project_id, title, notes, status, priority, due_on, snoozed_until, source, created_at, updated_at, closed_at, deleted_at, deleted_with)
		 VALUES (1, 1, 'Reply on ABC-123', 'Some notes', 'done', 2, '2026-10-20', '2026-10-18', 'acme/repo', '2026-10-14T09:00:00Z', '2026-10-15T09:00:00Z', '2026-10-15T09:00:00Z', '2026-10-16T09:00:00Z', 1)`,
		// The newest issue purged, so the highest id given is above every stored id.
		`INSERT INTO issues (title, created_at, updated_at) VALUES ('Purged', '2026-10-14T09:00:00Z', '2026-10-14T09:00:00Z')`,
		`DELETE FROM issues WHERE id = 3`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{
		`INSERT INTO people (name, name_key, notes, private_notes, created_at, updated_at, deleted_at) VALUES ('Sam Lee', 'sam lee', 'notes', 'private', '2026-10-14T09:00:00Z', '2026-10-14T09:00:00Z', NULL), ('Alex Kim', 'alex kim', '', '', '2026-10-14T09:00:00Z', '2026-10-14T09:00:00Z', '2026-10-15T09:00:00Z')`,
		`INSERT INTO person_identities (person_id, service, value, value_key) VALUES (1, 'email', 'sam@example.com', 'sam@example.com')`,
		`INSERT INTO changesets (at, op, via, reason) VALUES ('2026-10-14T09:00:00Z', 'add_issue', 'test', 'seed')`,
		`INSERT INTO changes (changeset_id, kind, issue_id, fields) VALUES (1, 'issue_created', 1, '{"title":[null,"Parent"]}')`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	// Every column the issues hold now, as SQL literals.
	issueColumns := func(s *Store) []string {
		t.Helper()
		rows, err := s.db.QueryContext(ctx, `SELECT 'quote(' || name || ')' FROM pragma_table_info('issues')`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var columns []string
		for rows.Next() {
			var c string
			if err := rows.Scan(&c); err != nil {
				t.Fatal(err)
			}
			columns = append(columns, c)
		}
		return columns
	}
	issues := func(s *Store, columns []string) string {
		t.Helper()
		var out []string
		rows, err := s.db.QueryContext(ctx, `SELECT `+strings.Join(columns, ` || ',' || `)+` FROM issues ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var row string
			if err := rows.Scan(&row); err != nil {
				t.Fatal(err)
			}
			out = append(out, row)
		}
		return strings.Join(out, "\n")
	}
	personRows := func(s *Store) string {
		t.Helper()
		var value string
		if err := s.db.QueryRow(`SELECT group_concat(name || name_key || notes || private_notes || created_at || updated_at || COALESCE(deleted_at, ''), '|') FROM people`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	historyRows := func(s *Store) string {
		t.Helper()
		var value string
		if err := s.db.QueryRow(`SELECT cs.id || cs.at || cs.op || cs.via || cs.reason || c.id || c.kind || c.issue_id || c.fields FROM changesets cs JOIN changes c ON c.changeset_id = cs.id`).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	historyBefore := historyRows(s)
	peopleBefore := personRows(s)
	v1Columns := issueColumns(s)
	before := issues(s, v1Columns)
	s.Close()

	// Up to version 4 first, so a revision past 1 is there for the rebuild in
	// 0005 to keep.
	s, err = open(ctx, path, migrationsThrough(t, "0004_revisions.sql"))
	if err != nil {
		t.Fatalf("upgrade to version 4 error = %v", err)
	}
	// Existing issue gets a revision; Existing person gets a revision.
	for _, table := range []string{"issues", "people"} {
		if n := count(t, s, `SELECT COUNT(*) FROM `+table+` WHERE revision = 1`); n != 2 {
			t.Errorf("%s: %d migrated revisions, want 2", table, n)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE issues SET revision = 5, today_since = '2026-10-16' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	v4Columns := issueColumns(s)
	beforeRebuild := issues(s, v4Columns)
	s.Close()

	s, err = Open(ctx, path)
	if err != nil {
		t.Fatalf("upgrade Open() error = %v", err)
	}
	defer s.Close()
	if v, want := userVersion(t, s), latestVersion(t); v != want {
		t.Errorf("user_version = %d, want %d", v, want)
	}
	if after := issues(s, v1Columns); after != before {
		t.Errorf("issues after upgrade =\n%s\nwant\n%s", after, before)
	}
	if after := issues(s, v4Columns); after != beforeRebuild {
		t.Errorf("issues after the rebuild =\n%s\nwant\n%s", after, beforeRebuild)
	}
	// Ids kept: the purged newest issue's id is not given again.
	if is := mustAdd(t, s, NewIssue{Title: "After the upgrade"}); is.ID != 4 {
		t.Errorf("new issue id = %d, want 4", is.ID)
	}
	if after := historyRows(s); after != historyBefore {
		t.Error("migration changed history")
	}
	if after := personRows(s); after != peopleBefore {
		t.Errorf("people changed during migration: %s", after)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM person_identities WHERE value = 'sam@example.com'`); n != 1 {
		t.Error("identity lost during migration")
	}
	if n := count(t, s, `SELECT COUNT(*) FROM issues WHERE today_since IS NOT NULL`); n != 1 {
		t.Errorf("%d issues picked after the upgrade, want the one picked at version 4", n)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM preferences`); n != 0 {
		t.Errorf("%d preferences after the upgrade, want an empty table", n)
	}
}

// migrationsThrough is the migrations up to and including last, for opening a
// database at an older version.
func migrationsThrough(t *testing.T, last string) fstest.MapFS {
	t.Helper()
	names, err := fs.Glob(embedded, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	out := fstest.MapFS{}
	for _, name := range names {
		if base := path.Base(name); base <= last {
			data, err := fs.ReadFile(embedded, name)
			if err != nil {
				t.Fatal(err)
			}
			out[base] = &fstest.MapFile{Data: data}
		}
	}
	return out
}

func TestErrorCodes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	issue := mustAdd(t, s, NewIssue{Title: "Exists"})
	project := mustProject(t, s, "Billing migration")
	if _, err := s.AddLink(ctx, issue.ID, "https://github.com/acme/repo/pull/12"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		call      func() error
		wantErr   error
		wantField string
	}{
		{name: "invalid title", call: func() error { _, err := s.AddIssue(ctx, NewIssue{Title: " "}); return err }, wantErr: errs.Invalid, wantField: "title"},
		{name: "missing issue", call: func() error { _, err := s.GetIssue(ctx, 999); return err }, wantErr: errs.IssueNotFound},
		{name: "missing issue on update", call: func() error { _, err := s.UpdateIssue(ctx, 999, IssuePatch{Title: ptr("x")}); return err }, wantErr: errs.IssueNotFound},
		{name: "missing project", call: func() error { _, err := s.GetProject(ctx, 999); return err }, wantErr: errs.ProjectNotFound},
		{name: "duplicate project name", call: func() error { _, err := s.CreateProject(ctx, NewProject{Name: "billing MIGRATION"}); return err }, wantErr: errs.ProjectExists, wantField: "name"},
		{name: "duplicate link", call: func() error {
			_, err := s.AddLink(ctx, issue.ID, "https://github.com/acme/repo/pull/12/files")
			return err
		}, wantErr: errs.LinkExists, wantField: "url"},
		{name: "unknown project on issue", call: func() error {
			_, err := s.UpdateIssue(ctx, issue.ID, IssuePatch{ProjectID: ptr(project.ID + 100)})
			return err
		}, wantErr: errs.ProjectNotFound, wantField: "project_id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			var e *errs.Error
			if !errors.As(err, &e) || !e.Safe {
				t.Fatalf("error %v is not a safe errs.Error", err)
			}
			if e.Field != tt.wantField {
				t.Errorf("field = %q, want %q", e.Field, tt.wantField)
			}
		})
	}
}

func TestInternalErrorsHideDetail(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	issue := mustAdd(t, s, NewIssue{Title: "Exists"})
	s.Close() // every database call now fails

	tests := []struct {
		name string
		call func() error
	}{
		{name: "update issue", call: func() error { _, err := s.UpdateIssue(ctx, issue.ID, IssuePatch{Title: ptr("y")}); return err }},
		{name: "list issues", call: func() error { _, err := s.ListIssues(ctx, query.View{}); return err }},
		{name: "get issue", call: func() error { _, err := s.GetIssue(ctx, issue.ID); return err }},
		{name: "list projects", call: func() error { _, err := s.ListProjects(ctx, query.View{}); return err }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if !errors.Is(err, errs.Internal) {
				t.Fatalf("error = %v, want internal", err)
			}
			code, msg := errs.Public(err)
			if code != errs.Internal || msg != errs.InternalMessage {
				t.Errorf("Public() = %q, %q", code, msg)
			}
			if !errors.Is(err, sql.ErrConnDone) && !strings.Contains(err.Error(), "closed") {
				t.Errorf("detail lost: %v", err)
			}
		})
	}
}

func TestTimestampsStoredInUTC(t *testing.T) {
	t.Parallel()
	s, c := newTestStore(t)
	zone := time.FixedZone("UTC-7", -7*3600)
	c.t = time.Date(2026, 10, 14, 20, 30, 15, 500, zone)

	is := mustAdd(t, s, NewIssue{Title: "Zoned"})

	var raw string
	if err := s.db.QueryRow("SELECT created_at FROM issues WHERE id = ?", is.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if raw != "2026-10-15T03:30:15Z" {
		t.Errorf("created_at stored as %q, want 2026-10-15T03:30:15Z", raw)
	}
}

// TestOlderDatabaseSomeday exercises the new rebuild from its immediate predecessor,
// with the relationships and Doing data that did not exist at version 1.
func TestOlderDatabaseSomeday(t *testing.T) {
	t.Parallel()
	for _, empty := range []bool{false, true} {
		t.Run(strconv.FormatBool(empty), func(t *testing.T) {
			ctx := quiet()
			dbpath := filepath.Join(t.TempDir(), "migration.db")
			s, err := open(ctx, dbpath, migrationsThrough(t, "0005_doing.sql"))
			if err != nil {
				t.Fatal(err)
			}
			c := time.Date(2026, 10, 26, 9, 0, 0, 0, time.UTC)
			s.now = func() time.Time { return c }
			mustRoster(t, s)
			p, err := s.CreateProject(ctx, NewProject{Name: "Migration"})
			if err != nil {
				t.Fatal(err)
			}
			is := mustAdd(t, s, NewIssue{Title: "work", Status: StatusDoing, ProjectID: &p.ID, OwedTo: []int64{sam}, Links: []string{"https://example.com/work"}})
			child := mustAdd(t, s, NewIssue{Title: "child", ParentID: is.ID})
			relate(t, s, is.ID, RelationBlocks, child.ID)
			if err := s.AddLabel(ctx, is.ID, "review"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.AddComment(ctx, is.ID, "context"); err != nil {
				t.Fatal(err)
			}
			high := mustAdd(t, s, NewIssue{Title: "purged"})
			mustDelete(t, s, high.ID)
			if err := s.PurgeIssue(ctx, high.ID); err != nil {
				t.Fatal(err)
			}
			before, err := s.GetIssue(ctx, is.ID)
			if err != nil {
				t.Fatal(err)
			}
			history, err := s.History(ctx, query.View{PerPage: query.EveryMatch})
			if err != nil {
				t.Fatal(err)
			}
			if empty {
				mustDelete(t, s, is.ID)
				if err := s.PurgeIssue(ctx, is.ID); err != nil {
					t.Fatal(err)
				}
			}
			s.Close()
			s, err = Open(ctx, dbpath)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			s.now = func() time.Time { return c }
			if !empty {
				after, err := s.GetIssue(ctx, is.ID)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(before, after) {
					t.Fatalf("migration changed issue: before=%+v after=%+v", before, after)
				}
				got, err := s.History(ctx, query.View{PerPage: query.EveryMatch})
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(history, got) {
					t.Fatal("migration changed history")
				}
			}
			added := mustAdd(t, s, NewIssue{Title: "new", Status: StatusSomeday})
			if added.ID <= high.ID {
				t.Fatalf("reused id %d, prior highest %d", added.ID, high.ID)
			}
		})
	}
}
