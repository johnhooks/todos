package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func history(t *testing.T, s *Store, v query.View) []Changeset {
	t.Helper()
	page, err := s.History(context.Background(), v)
	if err != nil {
		t.Fatalf("History(%+v) error = %v", v, err)
	}
	return page.Items
}

func flat(sets []Changeset) []Change {
	var out []Change
	for _, cs := range sets {
		out = append(out, cs.Changes...)
	}
	return out
}

func kinds(changes []Change) []ChangeKind {
	out := make([]ChangeKind, len(changes))
	for i, c := range changes {
		out[i] = c.Kind
	}
	return out
}

func changesetCount(t *testing.T, s *Store) int {
	t.Helper()
	return count(t, s, `SELECT COUNT(*) FROM changesets`)
}

// latest returns an issue's newest changeset, which must hold one change.
func latest(t *testing.T, s *Store, issueID int64) (Changeset, Change) {
	t.Helper()
	sets := history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", issueID)}})
	if len(sets) == 0 {
		t.Fatalf("issue %d has no history", issueID)
	}
	cs := sets[len(sets)-1]
	if len(cs.Changes) != 1 {
		t.Fatalf("changeset %d has %d changes for issue %d, want 1", cs.ID, len(cs.Changes), issueID)
	}
	return cs, cs.Changes[0]
}

func sameFields(got map[string]FieldDiff, want map[string]FieldDiff) bool {
	return reflect.DeepEqual(got, want)
}

// dump renders every row of table in id order, for comparing before and after.
// oldProjects and oldLabels are the columns those tables had before name
// keys, for comparing them across an upgrade that adds name_key.
const (
	oldProjects = `(SELECT id, name, description, status, target_on, created_at, updated_at, closed_at, deleted_at FROM projects)`
	oldLabels   = `(SELECT id, name FROM labels)`
)

func dump(t *testing.T, db *sql.DB, table string) string {
	t.Helper()
	rows, err := db.Query(`SELECT * FROM ` + table + ` ORDER BY 1, 2`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var b strings.Builder
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		for i, c := range cols {
			fmt.Fprintf(&b, "%s=%v ", c, vals[i])
		}
		b.WriteString("\n")
	}
	return b.String()
}

func TestHistoryUpgrade(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	v2 := fstest.MapFS{}
	for _, name := range []string{"0001_initial.sql", "0002_soft_delete.sql"} {
		body, err := os.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		v2[name] = &fstest.MapFile{Data: body}
	}
	s, err := open(ctx, path, v2)
	if err != nil {
		t.Fatal(err)
	}
	const at = "'2026-10-01T09:00:00Z'"
	for _, q := range []string{
		`INSERT INTO projects (id, name, created_at, updated_at) VALUES (1, 'Billing migration', ` + at + `, ` + at + `)`,
		`INSERT INTO projects (id, name, created_at, updated_at, deleted_at) VALUES (3, 'Old', ` + at + `, ` + at + `, ` + at + `)`,
		`INSERT INTO issues (id, project_id, title, priority, created_at, updated_at) VALUES (1, 1, 'Parent', 2, ` + at + `, ` + at + `)`,
		`INSERT INTO issues (id, parent_id, project_id, title, created_at, updated_at, deleted_at, deleted_with)
			VALUES (4, 1, 1, 'Child', ` + at + `, ` + at + `, ` + at + `, 4)`,
		`INSERT INTO labels (id, name) VALUES (1, 'review')`,
		`INSERT INTO issue_labels (issue_id, label_id) VALUES (1, 1)`,
		`INSERT INTO links (issue_id, kind, ref, url, created_at) VALUES (1, 'github_pr', 'acme/repo#12', 'https://github.com/acme/repo/pull/12', ` + at + `)`,
		`INSERT INTO comments (id, issue_id, body, created_at) VALUES (2, 1, 'note', ` + at + `)`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	tables := []string{oldProjects, "issues", oldLabels, "issue_labels", "links", "comments"}
	before := map[string]string{}
	for _, table := range tables {
		before[table] = dump(t, s.db, table)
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
	for _, table := range tables {
		if after := dump(t, s.db, table); after != before[table] {
			t.Errorf("%s changed by the upgrade:\nbefore\n%safter\n%s", table, before[table], after)
		}
	}
	if n := count(t, s, `SELECT COUNT(*) FROM pragma_foreign_key_check`); n != 0 {
		t.Errorf("foreign_key_check reports %d rows", n)
	}
	if n := changesetCount(t, s); n != 0 {
		t.Errorf("upgrade back-filled %d changesets", n)
	}

	t.Run("ids continue past the largest", func(t *testing.T) {
		p := mustProject(t, s, "New")
		is := mustAdd(t, s, NewIssue{Title: "new"})
		if p.ID <= 3 || is.ID <= 4 {
			t.Errorf("new ids project %d, issue %d; want past 3 and 4", p.ID, is.ID)
		}
	})

	t.Run("issue from before", func(t *testing.T) {
		if _, err := s.UpdateIssue(ctx, 1, IssuePatch{Status: ptr(StatusDone)}); err != nil {
			t.Fatal(err)
		}
		if got := kinds(flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", 1)}}))); !slices.Equal(got, []ChangeKind{IssueUpdated}) {
			t.Errorf("history = %v, want one issue_updated", got)
		}
	})
}

func TestProvenance(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name       string
		ctx        context.Context
		wantErr    error
		wantField  string
		wantVia    string
		wantReason string
	}{
		{name: "none given", ctx: ctx},
		{
			name:       "reason given",
			ctx:        WithReason(WithVia(ctx, "cli"), "  superseded by ABC-9 "),
			wantVia:    "cli",
			wantReason: "superseded by ABC-9",
		},
		{name: "multi-line reason", ctx: WithReason(ctx, "one\ntwo"), wantErr: errs.Invalid, wantField: "reason"},
		{name: "multi-line entry point", ctx: WithVia(ctx, "cli\nweb"), wantErr: errs.Invalid, wantField: "via"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			is := mustAdd(t, s, NewIssue{Title: "a"})
			before := changesetCount(t, s)

			_, err := s.UpdateIssue(tt.ctx, is.ID, IssuePatch{Status: ptr(StatusDropped)})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				var e *errs.Error
				if !errors.As(err, &e) || e.Field != tt.wantField {
					t.Errorf("error field = %q, want %q", e.Field, tt.wantField)
				}
				if got := mustGet(t, s, is.ID).Status; got != StatusOpen {
					t.Errorf("status = %s, want open", got)
				}
				if n := changesetCount(t, s); n != before {
					t.Errorf("changesets = %d, want %d", n, before)
				}
				return
			}
			cs, _ := latest(t, s, is.ID)
			if cs.Op != "update_issue" || cs.Via != tt.wantVia || cs.Reason != tt.wantReason {
				t.Errorf("changeset op %q via %q reason %q, want update_issue %q %q", cs.Op, cs.Via, cs.Reason, tt.wantVia, tt.wantReason)
			}
		})
	}
}

func TestFieldListsMatchColumns(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	skip := []string{"id", "created_at", "updated_at", "deleted_at", "deleted_with", "name_key", "email_key", "github_key"}

	tests := []struct {
		table  string
		fields map[string]any
	}{
		{"issues", issueRow{}.fields()},
		{"projects", projectRow{}.fields()},
		{"people", personRow{}.fields()},
	}
	for _, tt := range tests {
		t.Run(tt.table, func(t *testing.T) {
			rows, err := s.db.Query(`SELECT name FROM pragma_table_info(?)`, tt.table)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			var columns []string
			for rows.Next() {
				var name string
				if err := rows.Scan(&name); err != nil {
					t.Fatal(err)
				}
				if !slices.Contains(skip, name) {
					columns = append(columns, name)
				}
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			var keys []string
			for k := range tt.fields {
				keys = append(keys, k)
			}
			slices.Sort(columns)
			slices.Sort(keys)
			if !slices.Equal(keys, columns) {
				t.Errorf("fields() keys = %v, want columns %v", keys, columns)
			}
		})
	}
}

func TestIssueChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("created", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "Reply on ABC-123", Priority: PriorityHigh, OwedTo: "Sam"})
		cs, c := latest(t, s, is.ID)
		want := map[string]FieldDiff{
			"title":    {nil, "Reply on ABC-123"},
			"status":   {nil, "open"},
			"priority": {nil, "high"},
			"owed_to":  {nil, "Sam"},
		}
		if cs.Op != "add_issue" || c.Kind != IssueCreated || !sameFields(c.Fields, want) {
			t.Errorf("got %s %s %v, want add_issue issue_created %v", cs.Op, c.Kind, c.Fields, want)
		}
	})

	t.Run("closing an issue", func(t *testing.T) {
		s, clk := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		clk.advance(time.Hour)
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDone)})
		cs, c := latest(t, s, is.ID)
		want := map[string]FieldDiff{
			"status":    {"open", "done"},
			"closed_at": {nil, formatTime(clk.t)},
		}
		if cs.Op != "update_issue" || !cs.At.Equal(clk.t) || c.Kind != IssueUpdated || !sameFields(c.Fields, want) {
			t.Errorf("got %s at %v %s %v, want update_issue at %v issue_updated %v", cs.Op, cs.At, c.Kind, c.Fields, clk.t, want)
		}
	})

	tests := []struct {
		name    string
		patch   IssuePatch
		wantErr error
	}{
		{"unchanged update", IssuePatch{Title: ptr("a"), Notes: ptr("n"), Priority: ptr(PriorityHigh), Status: ptr(StatusOpen)}, nil},
		{"rejected update", IssuePatch{Status: ptr(Status("blocked"))}, errs.Invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, clk := newTestStore(t)
			is := mustAdd(t, s, NewIssue{Title: "a", Notes: "n", Priority: PriorityHigh})
			before := changesetCount(t, s)
			clk.advance(time.Hour)
			if _, err := s.UpdateIssue(ctx, is.ID, tt.patch); !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if n := changesetCount(t, s); n != before {
				t.Errorf("changesets = %d, want %d", n, before)
			}
			if got := mustGet(t, s, is.ID).UpdatedAt; !got.Equal(is.UpdatedAt) {
				t.Errorf("updated_at moved from %v to %v", is.UpdatedAt, got)
			}
		})
	}
}

func TestAttachmentChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name string
		run  func(s *Store, is Issue) error
		want Change
	}{
		{
			name: "label added",
			run:  func(s *Store, is Issue) error { return s.AddLabel(ctx, is.ID, "review") },
			want: Change{Kind: LabelAdded, Fields: map[string]FieldDiff{"label": {nil, "review"}}},
		},
		{
			name: "label removed keeps the stored spelling",
			run: func(s *Store, is Issue) error {
				if err := s.AddLabel(ctx, is.ID, "Review"); err != nil {
					return err
				}
				return s.RemoveLabel(ctx, is.ID, "review")
			},
			want: Change{Kind: LabelRemoved, Fields: map[string]FieldDiff{"label": {"Review", nil}}},
		},
		{
			name: "adding a link",
			run: func(s *Store, is Issue) error {
				_, err := s.AddLink(ctx, is.ID, prURL)
				return err
			},
			want: Change{Kind: LinkAdded, Fields: map[string]FieldDiff{"ref": {nil, "acme/repo#12"}, "url": {nil, prURL}}},
		},
		{
			name: "link removed",
			run: func(s *Store, is Issue) error {
				if _, err := s.AddLink(ctx, is.ID, prURL); err != nil {
					return err
				}
				_, err := s.RemoveLink(ctx, is.ID, "acme/repo#12")
				return err
			},
			want: Change{Kind: LinkRemoved, Fields: map[string]FieldDiff{"ref": {"acme/repo#12", nil}, "url": {prURL, nil}}},
		},
		{
			name: "comment added",
			run: func(s *Store, is Issue) error {
				_, err := s.AddComment(ctx, is.ID, "note")
				return err
			},
			want: Change{Kind: CommentAdded, CommentID: 1, Fields: map[string]FieldDiff{}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			is := mustAdd(t, s, NewIssue{Title: "a"})
			if err := tt.run(s, is); err != nil {
				t.Fatal(err)
			}
			_, c := latest(t, s, is.ID)
			want := tt.want
			want.ID, want.IssueID = c.ID, is.ID
			if !reflect.DeepEqual(c, want) {
				t.Errorf("change = %+v, want %+v", c, want)
			}
		})
	}
}

func TestDeleteRestoreChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("one write, several records", func(t *testing.T) {
		s, clk := newTestStore(t)
		a, b, c := tree(t, s)
		clk.advance(time.Hour)
		mustDelete(t, s, a.ID)
		got := history(t, s, query.View{Filters: []query.Filter{query.Where("at", query.OpAfterInc, clk.t.Format(time.RFC3339))}})
		if len(got) != 1 || got[0].Op != "delete_issue" {
			t.Fatalf("changesets since the delete = %+v, want one delete_issue", got)
		}
		var ids []int64
		for _, ch := range got[0].Changes {
			if ch.Kind != IssueDeleted {
				t.Errorf("change kind = %s, want issue_deleted", ch.Kind)
			}
			ids = append(ids, ch.IssueID)
		}
		if want := []int64{a.ID, b.ID, c.ID}; !slices.Equal(ids, want) {
			t.Errorf("deleted issues = %v, want %v", ids, want)
		}
	})

	t.Run("restore records only what it brings back", func(t *testing.T) {
		s, clk := newTestStore(t)
		a, b, _ := tree(t, s)
		mustDelete(t, s, b.ID)
		mustDelete(t, s, a.ID)
		clk.advance(time.Hour)
		if err := s.RestoreIssue(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		got := flat(history(t, s, query.View{Filters: []query.Filter{query.Where("at", query.OpAfterInc, clk.t.Format(time.RFC3339))}}))
		if len(got) != 1 || got[0].Kind != IssueRestored || got[0].IssueID != a.ID {
			t.Errorf("restore changes = %+v, want only issue %d restored", got, a.ID)
		}
	})

	t.Run("comment deleted and restored", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		cm, err := s.AddComment(ctx, is.ID, "note")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.DeleteComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.RestoreComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		got := flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}}))
		want := []ChangeKind{IssueCreated, CommentAdded, CommentDeleted, CommentRestored}
		if !slices.Equal(kinds(got), want) {
			t.Fatalf("history = %v, want %v", kinds(got), want)
		}
		for _, c := range got[1:] {
			if c.CommentID != cm.ID {
				t.Errorf("%s names comment %d, want %d", c.Kind, c.CommentID, cm.ID)
			}
		}
	})
}

func TestProjectChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("lifecycle", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustProject(t, s, "Billing migration")
		if _, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Status: ptr(ProjectPaused)}); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.RestoreProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		got := flat(history(t, s, query.View{Filters: []query.Filter{query.Is("project_id", p.ID)}}))
		want := []ChangeKind{ProjectCreated, ProjectUpdated, ProjectDeleted, ProjectRestored}
		if !slices.Equal(kinds(got), want) {
			t.Fatalf("history = %v, want %v", kinds(got), want)
		}
		if !sameFields(got[1].Fields, map[string]FieldDiff{"status": {"active", "paused"}}) {
			t.Errorf("update fields = %v", got[1].Fields)
		}
		if got[0].Fields["name"].New != "Billing migration" {
			t.Errorf("create fields = %v", got[0].Fields)
		}
	})

	t.Run("purging a project", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustProject(t, s, "Billing migration")
		live := mustAdd(t, s, NewIssue{Title: "live", ProjectID: ptr(p.ID)})
		gone := mustAdd(t, s, NewIssue{Title: "deleted", ProjectID: ptr(p.ID)})
		mustDelete(t, s, gone.ID)
		if err := s.DeleteProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgeProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		for _, is := range []Issue{live, gone} {
			cs, c := latest(t, s, is.ID)
			want := map[string]FieldDiff{"project_id": {p.ID, nil}}
			if cs.Op != "purge_project" || c.Kind != IssueUpdated || !sameFields(c.Fields, want) {
				t.Errorf("issue %d latest = %s %s %v, want purge_project issue_updated %v", is.ID, cs.Op, c.Kind, c.Fields, want)
			}
		}
	})
}

func TestPersonChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	byPerson := func(id int64) query.View {
		return query.View{Filters: []query.Filter{query.Is("person_id", id)}}
	}

	t.Run("setting a person's identity", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		if _, err := s.UpdatePerson(ctx, p.ID, PersonPatch{GitHub: ptr("samlee")}); err != nil {
			t.Fatal(err)
		}
		sets := history(t, s, byPerson(p.ID))
		cs := sets[len(sets)-1]
		want := map[string]FieldDiff{"github": {nil, "samlee"}}
		if cs.Op != "update_person" || len(cs.Changes) != 1 || cs.Changes[0].Kind != PersonUpdated ||
			cs.Changes[0].PersonID != p.ID || !sameFields(cs.Changes[0].Fields, want) {
			t.Errorf("latest = %s %+v, want update_person with person_updated for %d and %v", cs.Op, cs.Changes, p.ID, want)
		}
	})

	t.Run("a person's history", func(t *testing.T) {
		s, _ := newTestStore(t)
		mustPerson(t, s, NewPerson{Name: "Alex Kim"})
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		if _, err := s.UpdatePerson(ctx, p.ID, PersonPatch{SlackID: ptr("U0123ABCD")}); err != nil {
			t.Fatal(err)
		}
		sets := history(t, s, byPerson(p.ID))
		if want := []ChangeKind{PersonCreated, PersonUpdated}; len(sets) != 2 || !slices.Equal(kinds(flat(sets)), want) {
			t.Errorf("history = %d changesets %v, want 2 with %v", len(sets), kinds(flat(sets)), want)
		}
		if got := flat(sets)[0].Fields["name"].New; got != "Sam Lee" {
			t.Errorf("created name = %v", got)
		}
	})

	t.Run("private notes in history", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		if _, err := s.UpdatePerson(ctx, p.ID, PersonPatch{PrivateNotes: ptr("Ready for a lead role")}); err != nil {
			t.Fatal(err)
		}
		sets := history(t, s, byPerson(p.ID))
		c := sets[len(sets)-1].Changes[0]
		if want := map[string]FieldDiff{"private_notes": {nil, "Ready for a lead role"}}; c.Kind != PersonUpdated || !sameFields(c.Fields, want) {
			t.Errorf("latest change = %s %v, want person_updated %v", c.Kind, c.Fields, want)
		}
	})

	t.Run("deleting and restoring", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		if err := s.DeletePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.RestorePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		want := []ChangeKind{PersonCreated, PersonDeleted, PersonRestored}
		if got := kinds(flat(history(t, s, byPerson(p.ID)))); !slices.Equal(got, want) {
			t.Errorf("history = %v, want %v", got, want)
		}
	})
}

func TestPurgeErasesHistory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	empty := `SELECT COUNT(*) FROM changesets s WHERE NOT EXISTS (SELECT 1 FROM changes c WHERE c.changeset_id = s.id)`

	t.Run("purged issue", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, b, c := tree(t, s)
		keep := mustAdd(t, s, NewIssue{Title: "keep"})
		mustDelete(t, s, a.ID)
		if err := s.PurgeIssue(ctx, a.ID); err != nil {
			t.Fatal(err)
		}
		for _, id := range []int64{a.ID, b.ID, c.ID} {
			if _, err := s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", id)}}); !errors.Is(err, errs.IssueNotFound) {
				t.Errorf("History(issue %d) error = %v, want not found", id, err)
			}
		}
		if n := count(t, s, fmt.Sprintf(`SELECT COUNT(*) FROM changes WHERE issue_id IN (%d, %d, %d) OR comment_id IS NOT NULL`, a.ID, b.ID, c.ID)); n != 0 {
			t.Errorf("%d changes about purged issues remain", n)
		}
		if n := count(t, s, empty); n != 0 {
			t.Errorf("%d empty changesets remain", n)
		}
		if got := history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", keep.ID)}}); len(got) != 1 {
			t.Errorf("other issue's history = %v, want its create", kinds(flat(got)))
		}
	})

	t.Run("purged comment", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		gone, _ := s.AddComment(ctx, is.ID, "gone")
		kept, _ := s.AddComment(ctx, is.ID, "kept")
		if _, err := s.DeleteComment(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgeComment(ctx, gone.ID); err != nil {
			t.Fatal(err)
		}
		got := flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}}))
		if !slices.Equal(kinds(got), []ChangeKind{IssueCreated, CommentAdded}) || got[1].CommentID != kept.ID {
			t.Errorf("history = %+v, want create and the kept comment", got)
		}
		if n := count(t, s, empty); n != 0 {
			t.Errorf("%d empty changesets remain", n)
		}
	})

	t.Run("purged person", func(t *testing.T) {
		s, _ := newTestStore(t)
		other := mustPerson(t, s, NewPerson{Name: "Alex Kim"})
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		if err := s.DeletePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.History(ctx, query.View{Filters: []query.Filter{query.Is("person_id", p.ID)}}); !errors.Is(err, errs.PersonNotFound) {
			t.Errorf("History() error = %v, want person_not_found", err)
		}
		if n := count(t, s, fmt.Sprintf(`SELECT COUNT(*) FROM changes WHERE person_id = %d`, p.ID)); n != 0 {
			t.Errorf("%d person changes remain", n)
		}
		if got := kinds(flat(history(t, s, query.View{Filters: []query.Filter{query.Is("person_id", other.ID)}}))); !slices.Equal(got, []ChangeKind{PersonCreated}) {
			t.Errorf("other person's history = %v", got)
		}
		if n := count(t, s, empty); n != 0 {
			t.Errorf("%d empty changesets remain", n)
		}
	})

	t.Run("purged project keeps its issues' changes", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustProject(t, s, "Billing migration")
		is := mustAdd(t, s, NewIssue{Title: "a", ProjectID: ptr(p.ID)})
		if err := s.DeleteProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgeProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if n := count(t, s, fmt.Sprintf(`SELECT COUNT(*) FROM changes WHERE project_id = %d`, p.ID)); n != 0 {
			t.Errorf("%d project changes remain", n)
		}
		if got := kinds(flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}}))); !slices.Equal(got, []ChangeKind{IssueCreated, IssueUpdated}) {
			t.Errorf("issue history = %v", got)
		}
		if n := count(t, s, empty); n != 0 {
			t.Errorf("%d empty changesets remain", n)
		}
	})
}

func TestIdsNeverReused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name  string
		purge func(t *testing.T, s *Store) (old, next int64)
	}{
		{"project", func(t *testing.T, s *Store) (int64, int64) {
			mustProject(t, s, "First")
			p := mustProject(t, s, "Newest")
			if err := s.DeleteProject(ctx, p.ID); err != nil {
				t.Fatal(err)
			}
			if err := s.PurgeProject(ctx, p.ID); err != nil {
				t.Fatal(err)
			}
			return p.ID, mustProject(t, s, "Next").ID
		}},
		{"person", func(t *testing.T, s *Store) (int64, int64) {
			p := mustPerson(t, s, NewPerson{Name: "Newest"})
			if err := s.DeletePerson(ctx, p.ID); err != nil {
				t.Fatal(err)
			}
			if err := s.PurgePerson(ctx, p.ID); err != nil {
				t.Fatal(err)
			}
			return p.ID, mustPerson(t, s, NewPerson{Name: "Next"}).ID
		}},
		{"issue", func(t *testing.T, s *Store) (int64, int64) {
			is := mustAdd(t, s, NewIssue{Title: "newest"})
			mustDelete(t, s, is.ID)
			if err := s.PurgeIssue(ctx, is.ID); err != nil {
				t.Fatal(err)
			}
			return is.ID, mustAdd(t, s, NewIssue{Title: "next"}).ID
		}},
		{"comment", func(t *testing.T, s *Store) (int64, int64) {
			is := mustAdd(t, s, NewIssue{Title: "a"})
			cm, _ := s.AddComment(ctx, is.ID, "newest")
			if _, err := s.DeleteComment(ctx, cm.ID); err != nil {
				t.Fatal(err)
			}
			if err := s.PurgeComment(ctx, cm.ID); err != nil {
				t.Fatal(err)
			}
			next, _ := s.AddComment(ctx, is.ID, "next")
			return cm.ID, next.ID
		}},
		{"relation", func(t *testing.T, s *Store) (int64, int64) {
			a, b := mustAdd(t, s, NewIssue{Title: "a"}), mustAdd(t, s, NewIssue{Title: "b"})
			newest := func() int64 {
				return int64(count(t, s, `SELECT COALESCE(MAX(id), 0) FROM issue_relations`))
			}
			if err := s.AddRelation(ctx, a.ID, RelationBlocks, b.ID); err != nil {
				t.Fatal(err)
			}
			old := newest()
			if err := s.RemoveRelation(ctx, a.ID, b.ID); err != nil {
				t.Fatal(err)
			}
			if err := s.AddRelation(ctx, a.ID, RelationRelated, b.ID); err != nil {
				t.Fatal(err)
			}
			return old, newest()
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			old, next := tt.purge(t, s)
			if next <= old {
				t.Errorf("new %s id = %d, want greater than purged %d", tt.name, next, old)
			}
		})
	}
}

func TestHistoryRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("one timeline", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		other := mustAdd(t, s, NewIssue{Title: "other"})
		if err := s.AddLabel(ctx, is.ID, "review"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddComment(ctx, is.ID, "note"); err != nil {
			t.Fatal(err)
		}
		mustUpdate(t, s, other.ID, IssuePatch{Notes: ptr("x")})
		mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDone)})
		sets := history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})
		want := []ChangeKind{IssueCreated, LabelAdded, CommentAdded, IssueUpdated}
		if len(sets) != 4 || !slices.Equal(kinds(flat(sets)), want) {
			t.Errorf("history = %d changesets %v, want 4 with %v", len(sets), kinds(flat(sets)), want)
		}
	})

	t.Run("only the asked-for record", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, b, _ := tree(t, s)
		mustDelete(t, s, a.ID)
		cs, c := latest(t, s, b.ID)
		if cs.Op != "delete_issue" || c.IssueID != b.ID {
			t.Errorf("latest for issue %d = %s with issue %d", b.ID, cs.Op, c.IssueID)
		}
	})

	t.Run("since a time", func(t *testing.T) {
		s, clk := newTestStore(t)
		mustAdd(t, s, NewIssue{Title: "yesterday"})
		clk.advance(24 * time.Hour)
		since := clk.t
		a, b, c := tree(t, s)
		p := mustProject(t, s, "Billing migration")
		mustDelete(t, s, a.ID)
		sets := history(t, s, query.View{Filters: []query.Filter{query.Where("at", query.OpAfterInc, since.Format(time.RFC3339))}})
		ops := make([]string, len(sets))
		for i, cs := range sets {
			ops[i] = cs.Op
		}
		want := []string{"add_issue", "add_issue", "add_issue", "add_comment", "add_link", "add_label", "create_project", "delete_issue"}
		if !slices.Equal(ops, want) {
			t.Fatalf("ops since = %v, want %v", ops, want)
		}
		if got := sets[6].Changes[0].ProjectID; got != p.ID {
			t.Errorf("create_project change names project %d, want %d", got, p.ID)
		}
		if n := len(sets[7].Changes); n != 3 {
			t.Errorf("delete changeset holds %d changes, want all 3 (issues %d, %d, %d)", n, a.ID, b.ID, c.ID)
		}
	})

	t.Run("deleted records keep their history", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		p := mustProject(t, s, "Billing migration")
		mustDelete(t, s, is.ID)
		if err := s.DeleteProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if got := kinds(flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}}))); !slices.Equal(got, []ChangeKind{IssueCreated, IssueDeleted}) {
			t.Errorf("issue history = %v", got)
		}
		if got := kinds(flat(history(t, s, query.View{Filters: []query.Filter{query.Is("project_id", p.ID)}}))); !slices.Equal(got, []ChangeKind{ProjectCreated, ProjectDeleted}) {
			t.Errorf("project history = %v", got)
		}
	})

	tests := []struct {
		name    string
		filter  query.View
		wantErr error
	}{
		{"missing issue", query.View{Filters: []query.Filter{query.Is("issue_id", 999)}}, errs.IssueNotFound},
		{"missing project", query.View{Filters: []query.Filter{query.Is("project_id", 999)}}, errs.ProjectNotFound},
		{"missing person", query.View{Filters: []query.Filter{query.Is("person_id", 999)}}, errs.PersonNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			_, err := s.History(ctx, tt.filter)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("History() error = %v, wantErr %v", err, tt.wantErr)
			}
			if _, msg := errs.Public(err); !strings.Contains(msg, "999") {
				t.Errorf("message %q does not name the id", msg)
			}
		})
	}
}

func TestHistoryPaging(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, c := newTestStore(t)
	is := mustAdd(t, s, NewIssue{Title: "x"})
	for i := range 29 {
		c.advance(time.Minute)
		mustUpdate(t, s, is.ID, IssuePatch{Notes: ptr(fmt.Sprint(i))})
	}
	ofIssue := query.Is("issue_id", is.ID)

	t.Run("latest first, one page", func(t *testing.T) {
		page, err := s.History(ctx, query.View{Filters: []query.Filter{ofIssue},
			Sort: &query.Sort{Field: "at", Direction: query.Desc}, PerPage: 10})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 10 || page.Total != 30 || page.TotalPages != 3 {
			t.Fatalf("got %d changesets, total %d, %d pages; want 10 of 30 in 3", len(page.Items), page.Total, page.TotalPages)
		}
		for i := 1; i < len(page.Items); i++ {
			if !page.Items[i-1].At.After(page.Items[i].At) {
				t.Fatalf("changesets %d and %d are not newest first", i-1, i)
			}
		}
		if got := page.Items[0].Changes[0].Fields["notes"].New; got != "28" {
			t.Errorf("newest change sets notes to %v, want 28", got)
		}
	})

	t.Run("pages count changesets, not changes", func(t *testing.T) {
		// One write that changes two issues is one changeset with two changes.
		mustAdd(t, s, NewIssue{Title: "child", ParentID: is.ID})
		if err := s.DeleteIssue(ctx, is.ID); err != nil {
			t.Fatal(err)
		}
		page, err := s.History(ctx, query.View{Sort: &query.Sort{Field: "at", Direction: query.Desc}, PerPage: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || len(page.Items[0].Changes) != 2 || page.Total != 32 {
			t.Errorf("got %d changesets, %d changes in the first, total %d; want 1, 2 and 32", len(page.Items), len(page.Items[0].Changes), page.Total)
		}
	})

	t.Run("past the end", func(t *testing.T) {
		page, err := s.History(ctx, query.View{Filters: []query.Filter{ofIssue}, Page: 9, PerPage: 10})
		if err != nil || len(page.Items) != 0 || page.Total != 31 {
			t.Errorf("got %d changesets, total %d, err %v; want none of 31", len(page.Items), page.Total, err)
		}
	})

	t.Run("on a day", func(t *testing.T) {
		for day, want := range map[string]int{"2026-10-13": 0, "2026-10-14": 32} {
			page, err := s.History(ctx, query.View{Filters: []query.Filter{query.Where("at", query.OpOn, day)}})
			if err != nil || page.Total != want {
				t.Errorf("history on %s: total %d, err %v; want %d", day, page.Total, err, want)
			}
		}
	})

	t.Run("search rejected", func(t *testing.T) {
		if _, err := s.History(ctx, query.View{Search: "rebase"}); !errors.Is(err, errs.Invalid) {
			t.Errorf("err = %v, want invalid", err)
		}
	})
}
