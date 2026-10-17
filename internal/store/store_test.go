package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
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

func TestMigrations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("first Open() error = %v", err)
	}
	if v := userVersion(t, s); v != latestVersion(t) {
		t.Errorf("user_version after first open = %d, want %d", v, latestVersion(t))
	}
	s.Close()

	s, err = Open(ctx, path)
	if err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	defer s.Close()
	if v := userVersion(t, s); v != latestVersion(t) {
		t.Errorf("user_version after second open = %d, want %d", v, latestVersion(t))
	}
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
	if _, err := s.db.Exec("PRAGMA user_version = 7"); err != nil {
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
	_, msg := errs.Public(err)
	if !strings.Contains(msg, "7") || !strings.Contains(msg, strconv.Itoa(latestVersion(t))) {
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

// The v1 rows are written with SQL because the store's own queries need the
// columns later migrations add.
func TestUpgradeKeepsData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	initial, err := os.ReadFile("migrations/0001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}

	s, err := open(ctx, path, fstest.MapFS{"0001_initial.sql": {Data: initial}})
	if err != nil {
		t.Fatal(err)
	}
	now := "2026-10-14T09:00:00Z"
	for _, q := range []string{
		`INSERT INTO projects (id, name, created_at, updated_at) VALUES (1, 'Billing migration', '` + now + `', '` + now + `')`,
		`INSERT INTO issues (id, project_id, title, created_at, updated_at) VALUES (1, 1, 'Survive the upgrade', '` + now + `', '` + now + `')`,
		`INSERT INTO comments (issue_id, body, created_at) VALUES (1, 'still here', '` + now + `')`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	s.Close()

	s, err = Open(ctx, path)
	if err != nil {
		t.Fatalf("upgrade Open() error = %v", err)
	}
	defer s.Close()
	if v := userVersion(t, s); v != latestVersion(t) {
		t.Errorf("user_version = %d, want %d", v, latestVersion(t))
	}
	got, err := s.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue() after upgrade error = %v", err)
	}
	if got.Title != "Survive the upgrade" || !got.DeletedAt.IsZero() {
		t.Errorf("issue after upgrade = %q, deleted %v", got.Title, got.DeletedAt)
	}
	if len(got.Comments) != 1 {
		t.Errorf("comments after upgrade = %d, want 1", len(got.Comments))
	}
	projects, err := s.ListProjects(ctx, query.View{})
	if err != nil || len(projects.Items) != 1 || projects.Items[0].OpenIssues != 1 {
		t.Errorf("ListProjects() after upgrade = %+v, %v", projects.Items, err)
	}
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
		{name: "missing issue", call: func() error { _, err := s.GetIssue(ctx, 999); return err }, wantErr: errs.NotFound},
		{name: "missing issue on update", call: func() error { _, err := s.UpdateIssue(ctx, 999, IssuePatch{Title: ptr("x")}); return err }, wantErr: errs.NotFound},
		{name: "missing project", call: func() error { _, err := s.GetProject(ctx, 999); return err }, wantErr: errs.NotFound},
		{name: "duplicate project name", call: func() error { _, err := s.CreateProject(ctx, NewProject{Name: "billing MIGRATION"}); return err }, wantErr: errs.Conflict, wantField: "name"},
		{name: "duplicate link", call: func() error {
			_, err := s.AddLink(ctx, issue.ID, "https://github.com/acme/repo/pull/12/files")
			return err
		}, wantErr: errs.Conflict, wantField: "url"},
		{name: "unknown project on issue", call: func() error {
			_, err := s.UpdateIssue(ctx, issue.ID, IssuePatch{ProjectID: ptr(project.ID + 100)})
			return err
		}, wantErr: errs.Invalid, wantField: "project_id"},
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
		{name: "add issue", call: func() error { _, err := s.AddIssue(ctx, NewIssue{Title: "x"}); return err }},
		{name: "update issue", call: func() error { _, err := s.UpdateIssue(ctx, issue.ID, IssuePatch{Title: ptr("y")}); return err }},
		{name: "list issues", call: func() error { _, err := s.ListIssues(ctx, query.View{}); return err }},
		{name: "get issue", call: func() error { _, err := s.GetIssue(ctx, issue.ID); return err }},
		{name: "add label", call: func() error { return s.AddLabel(ctx, issue.ID, "x") }},
		{name: "list projects", call: func() error { _, err := s.ListProjects(ctx, query.View{}); return err }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if !errors.Is(err, errs.Internal) {
				t.Fatalf("error = %v, want internal", err)
			}
			code, msg := errs.Public(err)
			if code != errs.CodeInternal || msg != errs.InternalMessage {
				t.Errorf("Public() = %q, %q", code, msg)
			}
			if !errors.Is(err, sql.ErrConnDone) && !strings.Contains(err.Error(), "closed") {
				t.Errorf("detail lost: %v", err)
			}
		})
	}
}

func TestUnchangedUpdateWritesNothing(t *testing.T) {
	t.Parallel()
	s, c := newTestStore(t)
	is := mustAdd(t, s, NewIssue{Title: "Same", Notes: "n", Priority: PriorityHigh})
	c.advance(time.Hour)

	got := mustUpdate(t, s, is.ID, IssuePatch{Title: ptr("Same"), Notes: ptr("n"), Priority: ptr(PriorityHigh), Status: ptr(StatusOpen)})
	if !got.UpdatedAt.Equal(is.UpdatedAt) {
		t.Errorf("updated_at moved from %v to %v on an unchanged update", is.UpdatedAt, got.UpdatedAt)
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
