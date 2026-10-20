package store

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"todos/internal/errs"
	"todos/internal/query"
)

// beforeNameKeys opens path with the migrations before name keys, runs
// stmts and closes it, giving a database as an older build left it.
func beforeNameKeys(t *testing.T, path string, stmts ...string) {
	t.Helper()
	ctx := context.Background()
	migrations, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if n, _ := strconv.Atoi(strings.SplitN(e.Name(), "_", 2)[0]); n < 6 {
			body, err := fs.ReadFile(migrations, e.Name())
			if err != nil {
				t.Fatal(err)
			}
			old[e.Name()] = &fstest.MapFile{Data: body}
		}
	}
	s, err := open(ctx, path, old)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range stmts {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

const at = "'2026-10-01T09:00:00Z'"

func TestNameKeysUpgrade(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	beforeNameKeys(t, path,
		`INSERT INTO projects (id, name, created_at, updated_at) VALUES (4, 'Équipe', `+at+`, `+at+`)`,
		`INSERT INTO projects (id, name, created_at, updated_at, deleted_at) VALUES (9, 'Old', `+at+`, `+at+`, `+at+`)`,
		`INSERT INTO labels (id, name) VALUES (3, 'Über')`,
	)
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("upgrade Open() error = %v", err)
	}
	defer s.Close()
	for _, tt := range []struct{ table, want string }{
		{"projects", "4 Équipe " + fold("Équipe") + "\n9 Old " + fold("Old") + "\n"},
		{"labels", "3 Über " + fold("Über") + "\n"},
	} {
		rows, err := s.db.QueryContext(ctx, `SELECT id, name, name_key FROM `+tt.table+` ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for rows.Next() {
			var id int64
			var name, key string
			if err := rows.Scan(&id, &name, &key); err != nil {
				t.Fatal(err)
			}
			b.WriteString(strconv.FormatInt(id, 10) + " " + name + " " + key + "\n")
		}
		rows.Close()
		if b.String() != tt.want {
			t.Errorf("%s = %q, want %q", tt.table, b.String(), tt.want)
		}
	}
	// The upgraded label is found by another case, so no second is made.
	is := mustAdd(t, s, NewIssue{Title: "x"})
	if err := s.AddLabel(ctx, is.ID, "über"); err != nil {
		t.Fatal(err)
	}
	if got := mustGet(t, s, is.ID).Labels; len(got) != 1 || got[0] != "Über" {
		t.Errorf("labels = %v, want the existing Über", got)
	}
}

func TestNamesThatClashUnderTheNewRules(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		stmt string
	}{
		{name: "projects", stmt: `INSERT INTO projects (name, created_at, updated_at) VALUES ('Équipe', ` + at + `, ` + at + `), ('équipe', ` + at + `, ` + at + `)`},
		{name: "labels", stmt: `INSERT INTO labels (name) VALUES ('Über'), ('über')`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "todos.db")
			beforeNameKeys(t, path, tt.stmt)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			s, err := Open(context.Background(), path)
			if err == nil {
				s.Close()
				t.Fatal("Open() succeeded, want the upgrade to fail")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Error("the database file changed")
			}
		})
	}
}

func TestProjectNames(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name      string
		run       func(t *testing.T, s *Store) error
		wantErr   error
		wantField string
		wantMsg   string
	}{
		{name: "error on duplicate name", run: func(t *testing.T, s *Store) error {
			mustProject(t, s, "Billing migration")
			_, err := s.CreateProject(ctx, NewProject{Name: "billing migration"})
			return err
		}, wantErr: errs.ProjectExists, wantField: "name", wantMsg: `A project named "billing migration" already exists.`},
		{name: "error on duplicate name with accents", run: func(t *testing.T, s *Store) error {
			mustProject(t, s, "Équipe")
			_, err := s.CreateProject(ctx, NewProject{Name: "équipe"})
			return err
		}, wantErr: errs.ProjectExists, wantField: "name"},
		{name: "error on name held by a deleted project", run: func(t *testing.T, s *Store) error {
			p := mustProject(t, s, "Équipe")
			if err := s.DeleteProject(ctx, p.ID); err != nil {
				return err
			}
			_, err := s.CreateProject(ctx, NewProject{Name: "ÉQUIPE"})
			return err
		}, wantErr: errs.ProjectExists, wantField: "name", wantMsg: `A deleted project is named "ÉQUIPE"; restore or purge it.`},
		{name: "error on accented rename clash", run: func(t *testing.T, s *Store) error {
			mustProject(t, s, "Équipe")
			p := mustProject(t, s, "Other")
			_, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Name: ptr("ÉQUIPE")})
			return err
		}, wantErr: errs.ProjectExists, wantField: "name"},
		{name: "renaming to another case of its own name", run: func(t *testing.T, s *Store) error {
			p := mustProject(t, s, "équipe")
			got, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Name: ptr("Équipe")})
			if err == nil && got.Name != "Équipe" {
				t.Errorf("name = %q", got.Name)
			}
			return err
		}},
		{name: "error on name of digits", run: func(t *testing.T, s *Store) error {
			_, err := s.CreateProject(ctx, NewProject{Name: "2026"})
			return err
		}, wantErr: errs.Invalid, wantField: "name", wantMsg: "Project name cannot be only digits; it would be read as an id."},
		{name: "name with digits", run: func(t *testing.T, s *Store) error {
			_, err := s.CreateProject(ctx, NewProject{Name: "Plan 2026"})
			return err
		}},
		{name: "error on rename to digits", run: func(t *testing.T, s *Store) error {
			p := mustProject(t, s, "Plan")
			_, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Name: ptr("12")})
			return err
		}, wantErr: errs.Invalid, wantField: "name"},
		{name: "editing a project already named with digits", run: func(t *testing.T, s *Store) error {
			p := mustProject(t, s, "Plan")
			if _, err := s.db.ExecContext(ctx, `UPDATE projects SET name = '2026', name_key = '2026' WHERE id = ?`, p.ID); err != nil {
				return err
			}
			_, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Status: ptr(ProjectPaused)})
			return err
		}},
		{name: "find by name", run: func(t *testing.T, s *Store) error {
			p := mustProject(t, s, "Billing migration")
			if err := s.DeleteProject(ctx, p.ID); err != nil {
				return err
			}
			got, err := s.ProjectByName(ctx, " BILLING MIGRATION ")
			if err == nil && (got.ID != p.ID || got.DeletedAt.IsZero()) {
				t.Errorf("found %d deleted %v, want deleted project %d", got.ID, got.DeletedAt, p.ID)
			}
			return err
		}},
		{name: "error on finding an unknown name", run: func(t *testing.T, s *Store) error {
			_, err := s.ProjectByName(ctx, "Nope")
			return err
		}, wantErr: errs.ProjectNotFound, wantMsg: `Project "Nope" does not exist.`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			err := tt.run(t, s)
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if tt.wantMsg != "" && err.Error() != tt.wantMsg {
				t.Errorf("message = %q, want %q", err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestLabelNamesFold(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	a := mustAdd(t, s, NewIssue{Title: "a"})
	b := mustAdd(t, s, NewIssue{Title: "b"})
	for _, l := range []struct {
		id   int64
		name string
	}{{a.ID, "Über"}, {b.ID, "über"}} {
		if err := s.AddLabel(ctx, l.id, l.name); err != nil {
			t.Fatal(err)
		}
	}
	labels, err := s.ListLabels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(labels) != 1 || labels[0].Name != "Über" || labels[0].Open != 2 {
		t.Errorf("labels = %+v, want one Über on 2 issues", labels)
	}
	p, err := s.ListIssues(ctx, query.View{Filters: []query.Filter{query.IsAny("labels", []string{"ÜBER"})}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != 2 {
		t.Errorf("labels is_any ÜBER = %d issues, want 2", len(p.Items))
	}
	if err := s.RemoveLabel(ctx, a.ID, "ÜBER"); err != nil {
		t.Fatal(err)
	}
	if got := mustGet(t, s, a.ID).Labels; len(got) != 0 {
		t.Errorf("labels after unlabel = %v", got)
	}
}

func TestFoldedSearchAndSorts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	for _, in := range []NewIssue{
		{Title: "Beta"}, {Title: "Café meeting", OwedTo: "Zoë"}, {Title: "alpha", Notes: "see the Ελληνικά notes"}, {Title: "éclair"}, {Title: "Éclair"},
	} {
		mustAdd(t, s, in)
	}
	// Cased against the search and the sort order, so neither passes unfolded.
	for _, name := range []string{"équipe Paris", "Beta", "alpha"} {
		mustProject(t, s, name)
	}
	issues := func(v query.View) []string {
		t.Helper()
		p, err := s.ListIssues(ctx, v)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, is := range p.Items {
			out = append(out, is.Title)
		}
		return out
	}
	projects := func(v query.View) []string {
		t.Helper()
		p, err := s.ListProjects(ctx, v)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range p.Items {
			out = append(out, p.Name)
		}
		return out
	}
	tests := []struct {
		name string
		got  func() []string
		want string
	}{
		{name: "search with accents", got: func() []string { return issues(query.View{Search: "CAFÉ"}) }, want: "[Café meeting]"},
		{name: "search notes in Greek", got: func() []string { return issues(query.View{Search: "ΕΛΛΗΝΙΚΆ"}) }, want: "[alpha]"},
		{name: "person with accents", got: func() []string {
			return issues(query.View{Filters: []query.Filter{query.Is("person", "ZOË")}})
		}, want: "[Café meeting]"},
		{name: "title sort", got: func() []string {
			return issues(query.View{Sort: &query.Sort{Field: "title", Direction: query.Asc}})
		}, want: "[alpha Beta Café meeting éclair Éclair]"},
		{name: "project search with accents", got: func() []string { return projects(query.View{Search: "ÉQUIPE"}) }, want: "[équipe Paris]"},
		{name: "project name sort", got: func() []string {
			return projects(query.View{Sort: &query.Sort{Field: "name", Direction: query.Asc}})
		}, want: "[alpha Beta équipe Paris]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Join(tt.got(), " "); "["+got+"]" != tt.want {
				t.Errorf("got [%s], want %s", got, tt.want)
			}
		})
	}
}
