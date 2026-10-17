package store

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

const prURL = "https://github.com/acme/repo/pull/12"

// tree adds issue a with sub-issue b, which has sub-issue c. a carries a
// comment, a link and the label review.
func tree(t *testing.T, s *Store) (a, b, c Issue) {
	t.Helper()
	ctx := context.Background()
	a = mustAdd(t, s, NewIssue{Title: "a"})
	b = mustAdd(t, s, NewIssue{Title: "b", ParentID: a.ID})
	c = mustAdd(t, s, NewIssue{Title: "c", ParentID: b.ID})
	if _, err := s.AddComment(ctx, a.ID, "first"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddLink(ctx, a.ID, prURL); err != nil {
		t.Fatal(err)
	}
	if err := s.AddLabel(ctx, a.ID, "review"); err != nil {
		t.Fatal(err)
	}
	return a, b, c
}

func mustDelete(t *testing.T, s *Store, id int64) {
	t.Helper()
	if err := s.DeleteIssue(context.Background(), id); err != nil {
		t.Fatalf("DeleteIssue(%d) error = %v", id, err)
	}
}

func mustGet(t *testing.T, s *Store, id int64) IssueDetail {
	t.Helper()
	d, err := s.GetIssue(context.Background(), id)
	if err != nil {
		t.Fatalf("GetIssue(%d) error = %v", id, err)
	}
	return d
}

func TestDeletedIssueRefusesWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name string
		run  func(s *Store, a Issue) error
	}{
		{"update", func(s *Store, a Issue) error {
			_, err := s.UpdateIssue(ctx, a.ID, IssuePatch{Status: ptr(StatusDone)})
			return err
		}},
		{"add comment", func(s *Store, a Issue) error { _, err := s.AddComment(ctx, a.ID, "late"); return err }},
		{"add label", func(s *Store, a Issue) error { return s.AddLabel(ctx, a.ID, "later") }},
		{"remove label", func(s *Store, a Issue) error { return s.RemoveLabel(ctx, a.ID, "review") }},
		{"add link", func(s *Store, a Issue) error {
			_, err := s.AddLink(ctx, a.ID, "https://github.com/acme/repo/pull/13")
			return err
		}},
		{"remove link", func(s *Store, a Issue) error {
			_, err := s.RemoveLink(ctx, a.ID, "acme/repo#12")
			return err
		}},
		{"add with deleted parent", func(s *Store, a Issue) error {
			_, err := s.AddIssue(ctx, NewIssue{Title: "child", ParentID: a.ID})
			return err
		}},
		{"move under deleted parent", func(s *Store, a Issue) error {
			other := mustAdd(t, s, NewIssue{Title: "other"})
			_, err := s.UpdateIssue(ctx, other.ID, IssuePatch{ParentID: ptr(a.ID)})
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			a, _, _ := tree(t, s)
			mustDelete(t, s, a.ID)
			before := mustGet(t, s, a.ID)
			c.advance(time.Hour)

			if err := tt.run(s, a); !errors.Is(err, errs.Conflict) {
				t.Fatalf("error = %v, want conflict", err)
			}
			if after := mustGet(t, s, a.ID); !reflect.DeepEqual(after, before) {
				t.Errorf("issue changed:\n got %+v\nwant %+v", after, before)
			}
			if n := count(t, s, fmt.Sprintf(`SELECT COUNT(*) FROM issues WHERE parent_id = %d`, a.ID)); n != 1 {
				t.Errorf("deleted issue has %d sub-issues, want 1", n)
			}
		})
	}
}

func TestDeleteIssue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("deleting a sub-tree", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, b, c := tree(t, s)
		mustDelete(t, s, a.ID)

		da := mustGet(t, s, a.ID)
		if da.DeletedAt.IsZero() {
			t.Fatal("issue a not deleted")
		}
		for _, id := range []int64{b.ID, c.ID} {
			if got := mustGet(t, s, id).DeletedAt; !got.Equal(da.DeletedAt) {
				t.Errorf("issue %d deleted at %v, want %v", id, got, da.DeletedAt)
			}
		}
		if da.Title != "a" || len(da.Comments) != 1 || len(da.Links) != 1 || !slices.Equal(da.Labels, []string{"review"}) {
			t.Errorf("deleted issue lost data: %+v", da)
		}
	})

	tests := []struct {
		name    string
		run     func(s *Store, c *clock, a Issue) error
		wantErr error
	}{
		{"deleting twice", func(s *Store, c *clock, a Issue) error {
			mustDelete(t, s, a.ID)
			c.advance(time.Hour)
			return s.DeleteIssue(ctx, a.ID)
		}, errs.Conflict},
		{"missing issue", func(s *Store, c *clock, a Issue) error { return s.DeleteIssue(ctx, 999) }, errs.NotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			a, _, _ := tree(t, s)
			first := c.t
			if err := tt.run(s, c, a); !errors.Is(err, tt.wantErr) {
				t.Fatalf("DeleteIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := mustGet(t, s, a.ID).DeletedAt; !got.IsZero() && !got.Equal(first) {
				t.Errorf("deleted time moved to %v", got)
			}
		})
	}
}

func TestRestoreIssue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("restoring a sub-tree", func(t *testing.T) {
		s, c := newTestStore(t)
		a, b, cc := tree(t, s)
		before := map[int64]IssueDetail{}
		for _, id := range []int64{a.ID, b.ID, cc.ID} {
			before[id] = mustGet(t, s, id)
		}
		c.advance(time.Hour)
		mustDelete(t, s, a.ID)
		c.advance(time.Hour)
		if err := s.RestoreIssue(ctx, a.ID); err != nil {
			t.Fatalf("RestoreIssue() error = %v", err)
		}
		for id, want := range before {
			if got := mustGet(t, s, id); !reflect.DeepEqual(got, want) {
				t.Errorf("issue %d after restore:\n got %+v\nwant %+v", id, got, want)
			}
		}
	})

	// Both deletes happen in the same second, so only deleted_with tells them apart.
	t.Run("sub-issue deleted earlier", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, b, _ := tree(t, s)
		mustDelete(t, s, b.ID)
		mustDelete(t, s, a.ID)
		if err := s.RestoreIssue(ctx, a.ID); err != nil {
			t.Fatalf("RestoreIssue() error = %v", err)
		}
		if !mustGet(t, s, a.ID).DeletedAt.IsZero() {
			t.Error("issue a still deleted")
		}
		if mustGet(t, s, b.ID).DeletedAt.IsZero() {
			t.Error("issue b restored with its parent")
		}
	})

	tests := []struct {
		name         string
		run          func(s *Store, a, b Issue) error
		wantErr      error
		wantBDeleted bool
	}{
		{"parent still deleted", func(s *Store, a, b Issue) error {
			mustDelete(t, s, a.ID)
			return s.RestoreIssue(ctx, b.ID)
		}, errs.Conflict, true},
		{"live issue", func(s *Store, a, b Issue) error { return s.RestoreIssue(ctx, b.ID) }, errs.Conflict, false},
		{"missing issue", func(s *Store, a, b Issue) error { return s.RestoreIssue(ctx, 999) }, errs.NotFound, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			a, b, _ := tree(t, s)
			if err := tt.run(s, a, b); !errors.Is(err, tt.wantErr) {
				t.Fatalf("RestoreIssue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := !mustGet(t, s, b.ID).DeletedAt.IsZero(); got != tt.wantBDeleted {
				t.Errorf("issue b deleted = %v, want %v", got, tt.wantBDeleted)
			}
		})
	}
}

func count(t *testing.T, s *Store, query string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPurgeIssue(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("purging a deleted issue", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, b, c := tree(t, s)
		keep := mustAdd(t, s, NewIssue{Title: "keep"})
		if _, err := s.AddComment(ctx, a.ID, "second"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddComment(ctx, keep.ID, "kept"); err != nil {
			t.Fatal(err)
		}
		mustDelete(t, s, a.ID)

		if err := s.PurgeIssue(ctx, a.ID); err != nil {
			t.Fatalf("PurgeIssue() error = %v", err)
		}
		for _, id := range []int64{a.ID, b.ID, c.ID} {
			if _, err := s.GetIssue(ctx, id); !errors.Is(err, errs.NotFound) {
				t.Errorf("GetIssue(%d) error = %v, want not found", id, err)
			}
		}
		if n := count(t, s, `SELECT COUNT(*) FROM comments`); n != 1 {
			t.Errorf("comments left = %d, want 1", n)
		}
		if n := count(t, s, `SELECT COUNT(*) FROM links`) + count(t, s, `SELECT COUNT(*) FROM issue_labels`); n != 0 {
			t.Errorf("links and label assignments left = %d", n)
		}
		labels, _ := s.ListLabels(ctx)
		if len(labels) != 1 || labels[0].Name != "review" {
			t.Errorf("labels = %v, want review kept", labels)
		}
	})

	t.Run("purging a sub-issue under a live parent", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, b, c := tree(t, s)
		sibling := mustAdd(t, s, NewIssue{Title: "sibling", ParentID: a.ID})
		mustDelete(t, s, b.ID)
		if err := s.PurgeIssue(ctx, b.ID); err != nil {
			t.Fatalf("PurgeIssue() error = %v", err)
		}
		for _, id := range []int64{b.ID, c.ID} {
			if _, err := s.GetIssue(ctx, id); !errors.Is(err, errs.NotFound) {
				t.Errorf("GetIssue(%d) error = %v, want not found", id, err)
			}
		}
		got := mustGet(t, s, a.ID)
		if !got.DeletedAt.IsZero() || !slices.Equal(ids(got.SubIssues), []int64{sibling.ID}) || len(got.Comments) != 1 {
			t.Errorf("parent after purge: deleted %v, sub-issues %v, comments %d", got.DeletedAt, ids(got.SubIssues), len(got.Comments))
		}
	})

	t.Run("purging a live issue", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, _, _ := tree(t, s)
		before := mustGet(t, s, a.ID)
		if err := s.PurgeIssue(ctx, a.ID); !errors.Is(err, errs.Conflict) {
			t.Fatalf("PurgeIssue() error = %v, want conflict", err)
		}
		if got := mustGet(t, s, a.ID); !reflect.DeepEqual(got, before) {
			t.Errorf("issue changed: %+v", got)
		}
	})
}

func TestDeletedIssuesInReads(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	p := mustProject(t, s, "Billing migration")
	parent := mustAdd(t, s, NewIssue{Title: "parent", ProjectID: ptr(p.ID)})
	var subs []Issue
	for _, title := range []string{"one", "two", "three"} {
		subs = append(subs, mustAdd(t, s, NewIssue{Title: title, ParentID: parent.ID}))
	}
	done := mustAdd(t, s, NewIssue{Title: "done", Status: StatusDone})
	for _, is := range []Issue{parent, subs[0]} {
		if err := s.AddLabel(ctx, is.ID, "review"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddLink(ctx, is.ID, prURL); err != nil {
			t.Fatal(err)
		}
	}
	mustDelete(t, s, subs[0].ID)
	mustDelete(t, s, done.ID)

	t.Run("hidden from the list", func(t *testing.T) {
		got, _ := list(ctx, s, query.IsAny("status", Statuses()))
		if want := []int64{parent.ID, subs[1].ID, subs[2].ID}; !slices.Equal(ids(got), want) {
			t.Errorf("ListIssues() = %v, want %v", ids(got), want)
		}
	})
	t.Run("link-ref filter", func(t *testing.T) {
		got, _ := list(ctx, s, query.Is("link", prURL))
		if want := []int64{parent.ID}; !slices.Equal(ids(got), want) {
			t.Errorf("ListIssues(LinkRef) = %v, want %v", ids(got), want)
		}
	})
	t.Run("listing deleted issues", func(t *testing.T) {
		got, _ := list(ctx, s, query.Is("deleted", true))
		if want := []int64{subs[0].ID, done.ID}; !slices.Equal(ids(got), want) {
			t.Fatalf("ListIssues(Deleted) = %v, want %v", ids(got), want)
		}
		for _, is := range got {
			if is.DeletedAt.IsZero() {
				t.Errorf("issue %d has no deleted time", is.ID)
			}
		}
	})
	t.Run("sub-issue counts", func(t *testing.T) {
		got, _ := list(ctx, s, query.Is("parent_id", nil))
		if len(got) != 1 || got[0].SubIssueCount != 2 {
			t.Errorf("ListIssues(TopLevel) = %+v, want parent with 2 sub-issues", got)
		}
	})
	t.Run("deleted issue not counted", func(t *testing.T) {
		labels, _ := s.ListLabels(ctx)
		if len(labels) != 1 || labels[0].Open != 1 {
			t.Errorf("ListLabels() = %v, want review with 1", labels)
		}
		// subs inherit the project, so four were in it before the delete.
		got, _ := s.GetProject(ctx, p.ID)
		if got.OpenIssues != 3 {
			t.Errorf("project open issues = %d, want 3", got.OpenIssues)
		}
	})
	t.Run("getting a deleted issue", func(t *testing.T) {
		if got := mustGet(t, s, done.ID); got.DeletedAt.IsZero() {
			t.Error("deleted issue returned without its deleted time")
		}
	})
	t.Run("live issue leaves out deleted sub-issues", func(t *testing.T) {
		got := mustGet(t, s, parent.ID)
		if want := []int64{subs[1].ID, subs[2].ID}; !slices.Equal(ids(got.SubIssues), want) {
			t.Errorf("sub-issues = %v, want %v", ids(got.SubIssues), want)
		}
	})
	t.Run("deleted issue keeps its sub-issues", func(t *testing.T) {
		s, _ := newTestStore(t)
		a, b, _ := tree(t, s)
		mustDelete(t, s, a.ID)
		if got := mustGet(t, s, a.ID); !slices.Equal(ids(got.SubIssues), []int64{b.ID}) {
			t.Errorf("sub-issues = %v, want [%d]", ids(got.SubIssues), b.ID)
		}
	})
}

func TestDeleteComment(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	setup := func(t *testing.T) (*Store, *clock, Issue, Comment) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		if _, err := s.AddComment(ctx, is.ID, "keep"); err != nil {
			t.Fatal(err)
		}
		cm, err := s.AddComment(ctx, is.ID, "PM wants the existing checkout flow")
		if err != nil {
			t.Fatal(err)
		}
		c.advance(time.Hour)
		return s, c, is, cm
	}

	t.Run("deleted comment hidden", func(t *testing.T) {
		s, c, is, cm := setup(t)
		if err := s.DeleteComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		got := mustGet(t, s, is.ID)
		if len(got.Comments) != 1 || got.Comments[0].Body != "keep" {
			t.Errorf("comments = %+v", got.Comments)
		}
		if !got.UpdatedAt.Equal(c.t) {
			t.Errorf("updated at %v, want %v", got.UpdatedAt, c.t)
		}
	})

	t.Run("restoring a comment", func(t *testing.T) {
		s, c, is, cm := setup(t)
		if err := s.DeleteComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		c.advance(time.Hour)
		if err := s.RestoreComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		got := mustGet(t, s, is.ID)
		if len(got.Comments) != 2 || got.Comments[1] != cm {
			t.Errorf("comments = %+v, want %+v restored", got.Comments, cm)
		}
		if !got.UpdatedAt.Equal(c.t) {
			t.Errorf("updated at %v, want %v", got.UpdatedAt, c.t)
		}
	})

	t.Run("purging a deleted comment", func(t *testing.T) {
		s, _, is, cm := setup(t)
		if err := s.DeleteComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgeComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		if n := count(t, s, `SELECT COUNT(*) FROM comments`); n != 1 {
			t.Errorf("comments stored = %d, want 1", n)
		}
		if got := mustGet(t, s, is.ID); len(got.Comments) != 1 {
			t.Errorf("comments = %+v", got.Comments)
		}
	})

	tests := []struct {
		name    string
		run     func(s *Store, is Issue, cm Comment) error
		wantErr error
	}{
		{"purging a live comment", func(s *Store, is Issue, cm Comment) error { return s.PurgeComment(ctx, cm.ID) }, errs.Conflict},
		{"restoring a live comment", func(s *Store, is Issue, cm Comment) error { return s.RestoreComment(ctx, cm.ID) }, errs.Conflict},
		{"deleting twice", func(s *Store, is Issue, cm Comment) error {
			if err := s.DeleteComment(ctx, cm.ID); err != nil {
				t.Fatal(err)
			}
			return s.DeleteComment(ctx, cm.ID)
		}, errs.Conflict},
		{"comment on a deleted issue", func(s *Store, is Issue, cm Comment) error {
			mustDelete(t, s, is.ID)
			return s.DeleteComment(ctx, cm.ID)
		}, errs.Conflict},
		{"missing comment", func(s *Store, is Issue, cm Comment) error { return s.DeleteComment(ctx, 999) }, errs.NotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, is, cm := setup(t)
			if err := tt.run(s, is, cm); !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if n := count(t, s, `SELECT COUNT(*) FROM comments`); n != 2 {
				t.Errorf("comments stored = %d, want 2", n)
			}
		})
	}
}

func TestDeleteProject(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	setup := func(t *testing.T) (*Store, *clock, Project, Issue) {
		s, c := newTestStore(t)
		p := mustProject(t, s, "Billing migration")
		is := mustAdd(t, s, NewIssue{Title: "a", ProjectID: ptr(p.ID)})
		c.advance(time.Hour)
		return s, c, p, is
	}
	mustDeleteProject := func(t *testing.T, s *Store, id int64) {
		t.Helper()
		if err := s.DeleteProject(ctx, id); err != nil {
			t.Fatalf("DeleteProject(%d) error = %v", id, err)
		}
	}

	t.Run("issues survive a delete", func(t *testing.T) {
		s, _, p, is := setup(t)
		mustDeleteProject(t, s, p.ID)
		got := mustGet(t, s, is.ID)
		if got.Status != StatusOpen || got.ProjectID != p.ID || got.ProjectName != "Billing migration" || !got.UpdatedAt.Equal(is.UpdatedAt) {
			t.Errorf("issue changed by project delete: %+v", got.Issue)
		}
	})

	t.Run("purging a project", func(t *testing.T) {
		s, c, p, is := setup(t)
		mustDeleteProject(t, s, p.ID)
		if err := s.PurgeProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetProject(ctx, p.ID); !errors.Is(err, errs.NotFound) {
			t.Errorf("GetProject() error = %v, want not found", err)
		}
		got := mustGet(t, s, is.ID)
		if got.ProjectID != 0 || !got.UpdatedAt.Equal(c.t) {
			t.Errorf("issue after purge: project %d, updated %v", got.ProjectID, got.UpdatedAt)
		}
	})

	t.Run("purging a project with deleted issues", func(t *testing.T) {
		s, _, p, is := setup(t)
		mustDelete(t, s, is.ID)
		mustDeleteProject(t, s, p.ID)
		if err := s.PurgeProject(ctx, p.ID); err != nil {
			t.Fatalf("PurgeProject() error = %v", err)
		}
		got := mustGet(t, s, is.ID)
		if got.ProjectID != 0 || got.DeletedAt.IsZero() {
			t.Errorf("issue after purge: project %d, deleted %v", got.ProjectID, got.DeletedAt)
		}
	})

	t.Run("restoring a project", func(t *testing.T) {
		s, _, p, _ := setup(t)
		before, _ := s.GetProject(ctx, p.ID)
		mustDeleteProject(t, s, p.ID)
		if err := s.RestoreProject(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if got, _ := s.GetProject(ctx, p.ID); got != before {
			t.Errorf("project after restore = %+v, want %+v", got, before)
		}
	})

	t.Run("hidden from the list", func(t *testing.T) {
		s, c, p, _ := setup(t)
		older := mustProject(t, s, "Older")
		live := mustProject(t, s, "Live")
		mustDeleteProject(t, s, older.ID)
		c.advance(time.Hour)
		mustDeleteProject(t, s, p.ID)

		got, _ := s.ListProjects(ctx, query.View{Filters: []query.Filter{query.IsAny("status", ProjectStatuses())}})
		if len(got.Items) != 1 || got.Items[0].ID != live.ID {
			t.Errorf("ListProjects() = %+v, want only %q", got.Items, live.Name)
		}
		// Undated, so in name order.
		first, second := p, older
		if strings.ToLower(older.Name) < strings.ToLower(p.Name) {
			first, second = older, p
		}
		deleted, _ := s.ListProjects(ctx, query.View{Filters: []query.Filter{query.Is("deleted", true)}})
		if len(deleted.Items) != 2 || deleted.Items[0].ID != first.ID || deleted.Items[1].ID != second.ID {
			t.Errorf("deleted projects = %+v, want %q then %q", deleted.Items, first.Name, second.Name)
		}
		if one, _ := s.GetProject(ctx, p.ID); !one.DeletedAt.Equal(c.t) {
			t.Errorf("GetProject() deleted at %v, want %v", one.DeletedAt, c.t)
		}
	})

	tests := []struct {
		name    string
		run     func(s *Store, p Project, is Issue) error
		wantErr error
	}{
		{"moving an issue into a deleted project", func(s *Store, p Project, is Issue) error {
			other := mustAdd(t, s, NewIssue{Title: "other"})
			mustDeleteProject(t, s, p.ID)
			_, err := s.UpdateIssue(ctx, other.ID, IssuePatch{ProjectID: ptr(p.ID)})
			return err
		}, errs.Conflict},
		{"adding an issue to a deleted project", func(s *Store, p Project, is Issue) error {
			mustDeleteProject(t, s, p.ID)
			_, err := s.AddIssue(ctx, NewIssue{Title: "new", ProjectID: ptr(p.ID)})
			return err
		}, errs.Conflict},
		{"sub-issue inheriting a deleted project", func(s *Store, p Project, is Issue) error {
			mustDeleteProject(t, s, p.ID)
			_, err := s.AddIssue(ctx, NewIssue{Title: "new", ParentID: is.ID})
			return err
		}, errs.Conflict},
		{"name held by a deleted project", func(s *Store, p Project, is Issue) error {
			mustDeleteProject(t, s, p.ID)
			_, err := s.CreateProject(ctx, NewProject{Name: "billing migration"})
			return err
		}, errs.Conflict},
		{"updating a deleted project", func(s *Store, p Project, is Issue) error {
			mustDeleteProject(t, s, p.ID)
			_, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Status: ptr(ProjectDone)})
			return err
		}, errs.Conflict},
		{"deleting twice", func(s *Store, p Project, is Issue) error {
			mustDeleteProject(t, s, p.ID)
			return s.DeleteProject(ctx, p.ID)
		}, errs.Conflict},
		{"purging a live project", func(s *Store, p Project, is Issue) error { return s.PurgeProject(ctx, p.ID) }, errs.Conflict},
		{"restoring a live project", func(s *Store, p Project, is Issue) error { return s.RestoreProject(ctx, p.ID) }, errs.Conflict},
		{"missing project", func(s *Store, p Project, is Issue) error { return s.DeleteProject(ctx, 999) }, errs.NotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, p, is := setup(t)
			if err := tt.run(s, p, is); !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			got, err := s.GetProject(ctx, p.ID)
			if err != nil || got.Name != p.Name || got.Status != p.Status {
				t.Errorf("project changed: %+v, %v", got, err)
			}
			if n := count(t, s, `SELECT COUNT(*) FROM projects`); n != 1 {
				t.Errorf("projects stored = %d, want 1", n)
			}
			all, _ := list(ctx, s, append(everyLive, query.Is("project_id", p.ID))...)
			if len(all) != 1 {
				t.Errorf("issues in project = %v, want only %d", ids(all), is.ID)
			}
		})
	}
}
