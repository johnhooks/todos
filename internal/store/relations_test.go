package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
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

// openAt opens path with only the first n embedded migrations, to build a
// database as an earlier version left it.
func openAt(t *testing.T, path string, n int) *Store {
	t.Helper()
	all, err := fs.Sub(embedded, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(all, ".")
	if err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, e := range entries[:n] {
		body, err := fs.ReadFile(all, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		old[e.Name()] = &fstest.MapFile{Data: body}
	}
	s, err := open(context.Background(), path, old)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRelationsUpgrade(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	s := openAt(t, path, 4)
	// Written with SQL because the store's own writes need the new column.
	const at = `'2026-10-15T09:00:00Z'`
	for _, q := range []string{
		`INSERT INTO issues (id, title, created_at, updated_at) VALUES (1, 'Rebase the branch', ` + at + `, ` + at + `)`,
		`INSERT INTO issues (id, title, created_at, updated_at) VALUES (2, 'Deploy the branch', ` + at + `, ` + at + `)`,
		`INSERT INTO labels (id, name) VALUES (1, 'review')`,
		`INSERT INTO issue_labels (issue_id, label_id) VALUES (1, 1)`,
		`INSERT INTO comments (id, issue_id, body, created_at) VALUES (1, 2, 'after the rebase', ` + at + `)`,
		`INSERT INTO changesets (id, at, op) VALUES (1, ` + at + `, 'add_issue')`,
		`INSERT INTO changes (changeset_id, kind, issue_id, fields) VALUES (1, 'issue_created', 1, '{"title":[null,"Rebase the branch"]}')`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	// changes gains a column, so it is compared on the columns it had.
	const oldChanges = `(SELECT id, changeset_id, kind, issue_id, project_id, comment_id, fields FROM changes)`
	tables := []string{"issues", oldProjects, oldLabels, "issue_labels", "links", "comments", "changesets", oldChanges}
	before := map[string]string{}
	for _, table := range tables {
		before[table] = dump(t, s.db, table)
	}
	s.Close()

	s, err := Open(ctx, path)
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
	if n := count(t, s, `SELECT COUNT(*) FROM changes WHERE related_id IS NOT NULL`); n != 0 {
		t.Errorf("%d old changes name a related issue", n)
	}

	const add = `INSERT INTO issue_relations (issue_id, related_id, kind, created_at) VALUES (?, ?, ?, '2026-10-15T09:00:00Z')`
	if _, err := s.db.ExecContext(ctx, add, 1, 2, "blocks"); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name         string
		issue, other int64
		kind         string
	}{
		{"same pair reversed", 2, 1, "related"},
		{"same pair again", 1, 2, "duplicate"},
		{"itself", 1, 1, "related"},
		{"unknown kind", 2, 1, "depends"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, add, tt.issue, tt.other, tt.kind); err == nil {
				t.Error("insert succeeded, want a constraint failure")
			}
		})
	}
}

func TestChangesWithoutRelatedIssue(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	is := mustAdd(t, s, NewIssue{Title: "Rebase the branch"})
	mustUpdate(t, s, is.ID, IssuePatch{Status: ptr(StatusDone)})
	for _, c := range flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})) {
		if c.RelatedID != 0 {
			t.Errorf("%s change has RelatedID %d, want 0", c.Kind, c.RelatedID)
		}
	}
}

func relate(t *testing.T, s *Store, issue int64, kind RelationKind, other int64) {
	t.Helper()
	if err := s.AddRelation(context.Background(), issue, kind, other); err != nil {
		t.Fatalf("AddRelation(%d, %s, %d) error = %v", issue, kind, other, err)
	}
}

func relationsOf(t *testing.T, s *Store, id int64) []Relation {
	t.Helper()
	d, err := s.GetIssue(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return d.Relations
}

// sides renders relations as "kind id" for comparing.
func sides(rels []Relation) []string {
	out := []string{}
	for _, r := range rels {
		out = append(out, fmt.Sprintf("%s %d", r.Kind, r.IssueID))
	}
	return out
}

// fourIssues adds issues 1 to 4, so tests can name them by number.
func fourIssues(t *testing.T, s *Store) {
	t.Helper()
	for _, title := range []string{"Rebase the branch", "Deploy the branch", "Close the release", "Tidy the notes"} {
		mustAdd(t, s, NewIssue{Title: title})
	}
}

func TestAddRelation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name    string
		setup   func(s *Store)
		issue   int64
		kind    RelationKind
		other   int64
		wantErr error
		want1   []string // issue 1's relations afterwards
		want2   []string
	}{
		{name: "blocks", issue: 1, kind: RelationBlocks, other: 2,
			want1: []string{"blocks 2"}, want2: []string{"blocked_by 1"}},
		{name: "blocked by", issue: 2, kind: RelationBlockedBy, other: 1,
			want1: []string{"blocks 2"}, want2: []string{"blocked_by 1"}},
		{name: "related", issue: 2, kind: RelationRelated, other: 1,
			want1: []string{"related 2"}, want2: []string{"related 1"}},
		{name: "duplicate of", issue: 1, kind: RelationDuplicateOf, other: 2,
			want1: []string{"duplicate_of 2"}, want2: []string{"duplicated_by 1"}},
		{name: "unknown kind", issue: 1, kind: "depends", other: 2, wantErr: errs.Invalid,
			want1: []string{}, want2: []string{}},
		{name: "duplicated by is read only", issue: 1, kind: RelationDuplicatedBy, other: 2, wantErr: errs.Invalid,
			want1: []string{}, want2: []string{}},
		{name: "itself", issue: 1, kind: RelationRelated, other: 1, wantErr: errs.Invalid,
			want1: []string{}, want2: []string{}},
		{name: "missing issue", issue: 1, kind: RelationBlocks, other: 99, wantErr: errs.NotFound,
			want1: []string{}, want2: []string{}},
		{name: "second relation between the same issues",
			setup: func(s *Store) { relate(t, s, 1, RelationBlocks, 2) },
			issue: 2, kind: RelationRelated, other: 1, wantErr: errs.Conflict,
			want1: []string{"blocks 2"}, want2: []string{"blocked_by 1"}},
		{name: "same relation again",
			setup: func(s *Store) { relate(t, s, 1, RelationBlocks, 2) },
			issue: 1, kind: RelationBlocks, other: 2, wantErr: errs.Conflict,
			want1: []string{"blocks 2"}, want2: []string{"blocked_by 1"}},
		{name: "deleted issue",
			setup: func(s *Store) { mustDelete(t, s, 2) },
			issue: 1, kind: RelationRelated, other: 2, wantErr: errs.Conflict,
			want1: []string{}, want2: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			fourIssues(t, s)
			if tt.setup != nil {
				tt.setup(s)
			}
			c.advance(time.Hour)
			before := changesetSeq(t, s)
			err := s.AddRelation(ctx, tt.issue, tt.kind, tt.other)
			if !errors.Is(err, tt.wantErr) || (err == nil) != (tt.wantErr == nil) {
				t.Fatalf("AddRelation() error = %v, want %v", err, tt.wantErr)
			}
			if got := sides(relationsOf(t, s, 1)); !slices.Equal(got, tt.want1) {
				t.Errorf("issue 1 relations = %q, want %q", got, tt.want1)
			}
			if got := sides(relationsOf(t, s, 2)); tt.name != "deleted issue" && !slices.Equal(got, tt.want2) {
				t.Errorf("issue 2 relations = %q, want %q", got, tt.want2)
			}
			if tt.wantErr != nil {
				if n := changesetSeq(t, s) - before; n != 0 {
					t.Errorf("rejected write left %d changesets", n)
				}
				return
			}
			for _, id := range []int64{1, 2} {
				if is, _ := s.issue(ctx, id); !is.UpdatedAt.Equal(c.t) {
					t.Errorf("issue %d updated_at = %v, want %v", id, is.UpdatedAt, c.t)
				}
			}
		})
	}
}

func TestRelationChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	fourIssues(t, s)

	t.Run("adding a relation", func(t *testing.T) {
		relate(t, s, 1, RelationBlocks, 2)
		cs, _ := latest(t, s, 1)
		if cs.Op != "add_relation" {
			t.Errorf("op = %q, want add_relation", cs.Op)
		}
		sets := history(t, s, query.View{Filters: []query.Filter{query.Where("at", query.OpAfterInc, cs.At.Format(time.RFC3339))}})
		got := flat(sets[len(sets)-1:])
		want := []string{"relation_added 1 2 blocks", "relation_added 2 1 blocked_by"}
		if g := describe(got); !slices.Equal(g, want) {
			t.Errorf("changes = %q, want %q", g, want)
		}
	})

	t.Run("removing in either order", func(t *testing.T) {
		if err := s.RemoveRelation(ctx, 2, 1); err != nil {
			t.Fatal(err)
		}
		if got := sides(relationsOf(t, s, 1)); len(got) != 0 {
			t.Errorf("issue 1 relations = %q, want none", got)
		}
		_, ch := latest(t, s, 2)
		if ch.Kind != RelationRemoved || ch.RelatedID != 1 || !sameFields(ch.Fields, map[string]FieldDiff{"relation": {Old: "blocked_by"}}) {
			t.Errorf("issue 2 change = %+v, want relation_removed of blocked_by 1", ch)
		}
	})

	t.Run("removing a missing relation", func(t *testing.T) {
		if err := s.RemoveRelation(ctx, 1, 2); !errors.Is(err, errs.NotFound) {
			t.Errorf("RemoveRelation() error = %v, want not found", err)
		}
	})
}

// describe renders relation changes as "kind issue related relation".
func describe(changes []Change) []string {
	var out []string
	for _, c := range changes {
		rel := c.Fields["relation"]
		v := rel.New
		if v == nil {
			v = rel.Old
		}
		out = append(out, fmt.Sprintf("%s %d %d %v", c.Kind, c.IssueID, c.RelatedID, v))
	}
	return out
}

func TestBlockingLoop(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name    string
		setup   func(s *Store)
		issue   int64
		kind    RelationKind
		other   int64
		wantErr error
	}{
		{name: "blocking loop", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 2)
			relate(t, s, 2, RelationBlocks, 3)
		}, issue: 3, kind: RelationBlocks, other: 1, wantErr: errs.Conflict},
		{name: "loop from the blocked side", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 2)
			relate(t, s, 2, RelationBlocks, 3)
		}, issue: 1, kind: RelationBlockedBy, other: 3, wantErr: errs.Conflict},
		{name: "loop through a deleted issue", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 2)
			relate(t, s, 2, RelationBlocks, 3)
			mustDelete(t, s, 2)
		}, issue: 3, kind: RelationBlocks, other: 1, wantErr: errs.Conflict},
		{name: "two blockers of one issue", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 3)
		}, issue: 2, kind: RelationBlocks, other: 3},
		{name: "related does not loop", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 2)
			relate(t, s, 2, RelationBlocks, 3)
		}, issue: 3, kind: RelationRelated, other: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			fourIssues(t, s)
			tt.setup(s)
			err := s.AddRelation(ctx, tt.issue, tt.kind, tt.other)
			if !errors.Is(err, tt.wantErr) || (err == nil) != (tt.wantErr == nil) {
				t.Errorf("AddRelation() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDuplicates(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name       string
		setup      func(s *Store)
		issue      int64
		other      int64
		wantErr    error
		wantMsg    string // in the error
		wantStatus Status // issue's status afterwards
	}{
		{name: "marking a duplicate", issue: 1, other: 2, wantStatus: StatusDropped},
		{name: "waiting issue", setup: func(s *Store) {
			mustUpdate(t, s, 1, IssuePatch{Status: ptr(StatusWaiting), WaitingOn: ptr("QA")})
		}, issue: 1, other: 2, wantStatus: StatusDropped},
		{name: "done issue stays done", setup: func(s *Store) {
			mustUpdate(t, s, 1, IssuePatch{Status: ptr(StatusDone)})
		}, issue: 1, other: 2, wantStatus: StatusDone},
		{name: "duplicate of a duplicate", setup: func(s *Store) {
			relate(t, s, 1, RelationDuplicateOf, 2)
		}, issue: 3, other: 1, wantErr: errs.Conflict, wantMsg: "issue 2", wantStatus: StatusOpen},
		{name: "second original", setup: func(s *Store) {
			relate(t, s, 1, RelationDuplicateOf, 2)
		}, issue: 1, other: 3, wantErr: errs.Conflict, wantStatus: StatusDropped},
		{name: "issue with duplicates", setup: func(s *Store) {
			relate(t, s, 3, RelationDuplicateOf, 1)
		}, issue: 1, other: 2, wantErr: errs.Conflict, wantStatus: StatusOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			fourIssues(t, s)
			if tt.setup != nil {
				tt.setup(s)
			}
			err := s.AddRelation(ctx, tt.issue, RelationDuplicateOf, tt.other)
			if !errors.Is(err, tt.wantErr) || (err == nil) != (tt.wantErr == nil) {
				t.Fatalf("AddRelation() error = %v, want %v", err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("error %q does not name %q", err, tt.wantMsg)
			}
			is, _ := s.issue(ctx, tt.issue)
			if is.Status != tt.wantStatus {
				t.Errorf("status = %s, want %s", is.Status, tt.wantStatus)
			}
			if is.Status.closed() && is.ClosedAt.IsZero() {
				t.Error("closed issue has no closed time")
			}
		})
	}

	t.Run("one changeset with the drop", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationDuplicateOf, 2)
		sets := history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", 1)}})
		cs := sets[len(sets)-1]
		got := kinds(cs.Changes)
		if !slices.Equal(got, []ChangeKind{RelationAdded, IssueUpdated}) {
			t.Fatalf("issue 1 changes = %v, want relation_added then issue_updated", got)
		}
		if f := cs.Changes[1].Fields["status"]; f.Old != "open" || f.New != "dropped" {
			t.Errorf("status change = %+v, want open to dropped", f)
		}
		if got := describe(flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", 2)}}))[1:]); !slices.Equal(got, []string{"relation_added 2 1 duplicated_by"}) {
			t.Errorf("issue 2 changes = %q", got)
		}
	})

	t.Run("removing leaves the status", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationDuplicateOf, 2)
		if err := s.RemoveRelation(ctx, 1, 2); err != nil {
			t.Fatal(err)
		}
		if is, _ := s.issue(ctx, 1); is.Status != StatusDropped {
			t.Errorf("status = %s, want dropped", is.Status)
		}
	})
}

func TestBlockedIssues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	blocked := func(t *testing.T, s *Store, b bool) []string {
		t.Helper()
		items, err := list(ctx, s, query.Is("blocked", b))
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, is := range items {
			out = append(out, fmt.Sprint(is.ID, is.BlockedBy))
		}
		return out
	}
	tests := []struct {
		name        string
		setup       func(s *Store)
		wantBlocked []string
		wantFree    []string
	}{
		{name: "blocked list", setup: func(s *Store) { relate(t, s, 1, RelationBlocks, 2) },
			wantBlocked: []string{"2 [1]"}, wantFree: []string{"1 []", "3 []", "4 []"}},
		{name: "two blockers", setup: func(s *Store) {
			relate(t, s, 3, RelationBlocks, 2)
			relate(t, s, 1, RelationBlocks, 2)
		}, wantBlocked: []string{"2 [1 3]"}, wantFree: []string{"1 []", "3 []", "4 []"}},
		{name: "blocker closed", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 2)
			mustUpdate(t, s, 1, IssuePatch{Status: ptr(StatusDone)})
		}, wantFree: []string{"2 []", "3 []", "4 []"}},
		{name: "blocker waiting", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 2)
			mustUpdate(t, s, 1, IssuePatch{Status: ptr(StatusWaiting), WaitingOn: ptr("QA")})
		}, wantBlocked: []string{"2 [1]"}, wantFree: []string{"1 []", "3 []", "4 []"}},
		{name: "blocker deleted", setup: func(s *Store) {
			relate(t, s, 1, RelationBlocks, 2)
			mustDelete(t, s, 1)
		}, wantFree: []string{"2 []", "3 []", "4 []"}},
		{name: "related is not blocking", setup: func(s *Store) { relate(t, s, 1, RelationRelated, 2) },
			wantFree: []string{"1 []", "2 []", "3 []", "4 []"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			fourIssues(t, s)
			tt.setup(s)
			if got := blocked(t, s, true); !slices.Equal(got, tt.wantBlocked) {
				t.Errorf("blocked = %q, want %q", got, tt.wantBlocked)
			}
			if got := blocked(t, s, false); !slices.Equal(got, tt.wantFree) {
				t.Errorf("not blocked = %q, want %q", got, tt.wantFree)
			}
		})
	}

	t.Run("detail carries blockers", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationBlocks, 2)
		d, err := s.GetIssue(ctx, 2)
		if err != nil || !slices.Equal(d.BlockedBy, []int64{1}) {
			t.Errorf("BlockedBy = %v, %v; want [1]", d.BlockedBy, err)
		}
	})
}

func TestReadingRelations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("detail from the blocked side", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationBlocks, 2)
		rels := relationsOf(t, s, 2)
		want := []Relation{{Kind: RelationBlockedBy, IssueID: 1, Title: "Rebase the branch", Status: StatusOpen}}
		if !slices.Equal(rels, want) {
			t.Errorf("relations = %+v, want %+v", rels, want)
		}
	})

	t.Run("every kind in order", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		for range 2 {
			mustAdd(t, s, NewIssue{Title: "more"})
		}
		// An issue with duplicates cannot be one, so duplicate_of is read from issue 6.
		relate(t, s, 3, RelationBlocks, 4)
		relate(t, s, 1, RelationBlocks, 3)
		relate(t, s, 5, RelationRelated, 3)
		relate(t, s, 6, RelationDuplicateOf, 3)
		relate(t, s, 3, RelationRelated, 2)
		want := []string{"blocks 4", "blocked_by 1", "related 2", "related 5", "duplicated_by 6"}
		if got := sides(relationsOf(t, s, 3)); !slices.Equal(got, want) {
			t.Errorf("issue 3 relations = %q, want %q", got, want)
		}
		if got := sides(relationsOf(t, s, 6)); !slices.Equal(got, []string{"duplicate_of 3"}) {
			t.Errorf("issue 6 relations = %q, want duplicate_of 3", got)
		}
	})

	t.Run("other issue deleted and restored", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationRelated, 2)
		mustDelete(t, s, 1)
		if got := sides(relationsOf(t, s, 2)); len(got) != 0 {
			t.Errorf("relations while deleted = %q, want none", got)
		}
		if err := s.RestoreIssue(ctx, 1); err != nil {
			t.Fatal(err)
		}
		if got := sides(relationsOf(t, s, 2)); !slices.Equal(got, []string{"related 1"}) {
			t.Errorf("relations after restore = %q, want related 1", got)
		}
	})
}

func TestPurgeRelations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	purge := func(t *testing.T, s *Store, id int64) {
		t.Helper()
		mustDelete(t, s, id)
		if err := s.PurgeIssue(ctx, id); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("purged blocker", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationBlocks, 2)
		mustUpdate(t, s, 2, IssuePatch{Title: ptr("Deploy it")})
		purge(t, s, 1)
		d, err := s.GetIssue(ctx, 2)
		if err != nil {
			t.Fatal(err)
		}
		if len(d.Relations) != 0 || len(d.BlockedBy) != 0 {
			t.Errorf("relations %+v, blocked by %v; want none", d.Relations, d.BlockedBy)
		}
		got := kinds(flat(history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", 2)}})))
		if !slices.Equal(got, []ChangeKind{IssueCreated, IssueUpdated}) {
			t.Errorf("issue 2 history = %v, want its own changes without the relation", got)
		}
		if n := count(t, s, `SELECT COUNT(*) FROM changes WHERE related_id = 1`); n != 0 {
			t.Errorf("%d changes still name issue 1", n)
		}
	})

	t.Run("purged sub-issue", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		sub := mustAdd(t, s, NewIssue{Title: "sub", ParentID: 1})
		relate(t, s, sub.ID, RelationBlocks, 2)
		purge(t, s, 1)
		if n := count(t, s, `SELECT COUNT(*) FROM issue_relations`); n != 0 {
			t.Errorf("%d relations remain", n)
		}
		if got := sides(relationsOf(t, s, 2)); len(got) != 0 {
			t.Errorf("issue 2 relations = %q, want none", got)
		}
	})
}

func TestBlockingLoopAfterDelete(t *testing.T) {
	t.Parallel()
	for _, kind := range []RelationKind{RelationBlocks, RelationBlockedBy} {
		t.Run(string(kind), func(t *testing.T) {
			ctx := context.Background()
			s, c := newTestStore(t)
			fourIssues(t, s)
			relate(t, s, 1, RelationBlocks, 2)
			relate(t, s, 2, RelationBlocks, 3)
			mustDelete(t, s, 2)
			before1, before3 := mustGet(t, s, 1), mustGet(t, s, 3)
			beforeHistory := history(t, s, query.View{})
			if len(before3.BlockedBy) != 0 || len(before3.Relations) != 0 {
				t.Fatal("deleted blocker remains visible or active")
			}
			c.advance(time.Hour)
			from, to := int64(3), int64(1)
			if kind == RelationBlockedBy {
				from, to = to, from
			}
			if err := s.AddRelation(ctx, from, kind, to); !errors.Is(err, errs.Conflict) {
				t.Fatalf("AddRelation() = %v, want conflict", err)
			}
			if !reflect.DeepEqual(mustGet(t, s, 1), before1) || !reflect.DeepEqual(mustGet(t, s, 3), before3) {
				t.Error("rejection changed an endpoint")
			}
			if !reflect.DeepEqual(history(t, s, query.View{}), beforeHistory) {
				t.Error("rejection changed history")
			}
			if err := s.RestoreIssue(ctx, 2); err != nil {
				t.Fatal(err)
			}
			for id, want := range map[int64][]string{
				1: {"blocks 2"}, 2: {"blocks 3", "blocked_by 1"}, 3: {"blocked_by 2"},
			} {
				if got := sides(relationsOf(t, s, id)); !slices.Equal(got, want) {
					t.Errorf("issue %d relations = %v, want %v", id, got, want)
				}
			}
			if got := mustGet(t, s, 3).BlockedBy; !slices.Equal(got, []int64{2}) {
				t.Errorf("restored blockers = %v, want [2]", got)
			}
		})
	}
}

func TestBlockingLoopPreservedPaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, status := range []Status{StatusDone, StatusDropped} {
		t.Run(string(status), func(t *testing.T) {
			s, _ := newTestStore(t)
			fourIssues(t, s)
			relate(t, s, 1, RelationBlocks, 2)
			relate(t, s, 2, RelationBlocks, 3)
			mustUpdate(t, s, 2, IssuePatch{Status: &status})
			if err := s.AddRelation(ctx, 3, RelationBlocks, 1); !errors.Is(err, errs.Conflict) {
				t.Fatalf("AddRelation() = %v, want conflict", err)
			}
		})
	}
	t.Run("no return path", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationBlocks, 2)
		relate(t, s, 2, RelationBlocks, 3)
		mustDelete(t, s, 2)
		relate(t, s, 3, RelationBlocks, 4)
	})
	t.Run("purged path", func(t *testing.T) {
		s, _ := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationBlocks, 2)
		relate(t, s, 2, RelationBlocks, 3)
		mustDelete(t, s, 2)
		if err := s.PurgeIssue(ctx, 2); err != nil {
			t.Fatal(err)
		}
		relate(t, s, 3, RelationBlocks, 1)
	})
	t.Run("legacy loop terminates", func(t *testing.T) {
		s, c := newTestStore(t)
		fourIssues(t, s)
		relate(t, s, 1, RelationBlocks, 2)
		relate(t, s, 2, RelationBlocks, 3)
		// Seed the loop an older version could create through delete/restore.
		if _, err := s.db.ExecContext(ctx, `INSERT INTO issue_relations (issue_id, related_id, kind, created_at) VALUES (3, 1, 'blocks', ?)`, formatTime(c.t)); err != nil {
			t.Fatal(err)
		}
		bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		// Walking from 1 visits the legacy loop but never reaches 4.
		if err := s.AddRelation(bounded, 4, RelationBlocks, 1); err != nil {
			t.Fatalf("addition beside legacy loop failed: %v", err)
		}
	})
}
