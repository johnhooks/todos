package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func TestLabels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name    string
		run     func(t *testing.T, s *Store, c *clock, is Issue) error
		wantErr error
	}{
		{
			name: "created on first use",
			run: func(t *testing.T, s *Store, _ *clock, is Issue) error {
				if err := s.AddLabel(ctx, is.ID, "follow-up"); err != nil {
					return err
				}
				got, _ := s.GetIssue(ctx, is.ID)
				if len(got.Labels) != 1 || got.Labels[0] != "follow-up" {
					t.Errorf("labels = %v", got.Labels)
				}
				return nil
			},
		},
		{
			name: "same label in another case reuses the first spelling",
			run: func(t *testing.T, s *Store, _ *clock, is Issue) error {
				other := mustAdd(t, s, NewIssue{Title: "other"})
				if err := s.AddLabel(ctx, other.ID, "Review"); err != nil {
					return err
				}
				if err := s.AddLabel(ctx, is.ID, "review"); err != nil {
					return err
				}
				got, _ := s.GetIssue(ctx, is.ID)
				all, _ := s.ListLabels(ctx)
				if len(got.Labels) != 1 || got.Labels[0] != "Review" || len(all) != 1 {
					t.Errorf("labels = %v, all = %v", got.Labels, all)
				}
				return nil
			},
		},
		{
			name: "adding twice changes nothing",
			run: func(t *testing.T, s *Store, c *clock, is Issue) error {
				if err := s.AddLabel(ctx, is.ID, "follow-up"); err != nil {
					return err
				}
				first, _ := s.GetIssue(ctx, is.ID)
				c.advance(time.Hour)
				if err := s.AddLabel(ctx, is.ID, "FOLLOW-UP"); err != nil {
					return err
				}
				second, _ := s.GetIssue(ctx, is.ID)
				if len(second.Labels) != 1 || second.Revision != first.Revision || !second.UpdatedAt.Equal(first.UpdatedAt) {
					t.Errorf("labels = %v, updated %v -> %v", second.Labels, first.UpdatedAt, second.UpdatedAt)
				}
				return nil
			},
		},
		{
			name: "adding a label moves updated at",
			run: func(t *testing.T, s *Store, c *clock, is Issue) error {
				c.advance(time.Hour)
				if err := s.AddLabel(ctx, is.ID, "x"); err != nil {
					return err
				}
				got, _ := s.GetIssue(ctx, is.ID)
				if !got.UpdatedAt.After(is.UpdatedAt) {
					t.Error("updated at did not move")
				}
				return nil
			},
		},
		{
			name: "removed label still exists",
			run: func(t *testing.T, s *Store, c *clock, is Issue) error {
				if err := s.AddLabel(ctx, is.ID, "follow-up"); err != nil {
					return err
				}
				c.advance(time.Hour)
				if err := s.RemoveLabel(ctx, is.ID, "Follow-Up"); err != nil {
					return err
				}
				got, _ := s.GetIssue(ctx, is.ID)
				all, _ := s.ListLabels(ctx)
				if len(got.Labels) != 0 || len(all) != 1 {
					t.Errorf("labels = %v, all = %v", got.Labels, all)
				}
				if !got.UpdatedAt.Equal(c.t) {
					t.Errorf("updated at %v, want %v", got.UpdatedAt, c.t)
				}
				return nil
			},
		},
		{
			name: "removing trims the name as adding does",
			run: func(t *testing.T, s *Store, _ *clock, is Issue) error {
				if err := s.AddLabel(ctx, is.ID, "  padded  "); err != nil {
					return err
				}
				if err := s.RemoveLabel(ctx, is.ID, "  padded  "); err != nil {
					return err
				}
				got, _ := s.GetIssue(ctx, is.ID)
				if len(got.Labels) != 0 {
					t.Errorf("labels = %v", got.Labels)
				}
				return nil
			},
		},
		{name: "error on empty name", run: func(t *testing.T, s *Store, _ *clock, is Issue) error { return s.AddLabel(ctx, is.ID, "  ") }, wantErr: errs.Invalid},
		{name: "error on removing an empty name", run: func(t *testing.T, s *Store, _ *clock, is Issue) error { return s.RemoveLabel(ctx, is.ID, "  ") }, wantErr: errs.Invalid},
		{name: "error on multi-line name", run: func(t *testing.T, s *Store, _ *clock, is Issue) error { return s.AddLabel(ctx, is.ID, "a\nb") }, wantErr: errs.Invalid},
		{name: "error on removing an unknown label", run: func(t *testing.T, s *Store, _ *clock, is Issue) error { return s.RemoveLabel(ctx, is.ID, "nope") }, wantErr: errs.LabelNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			is := mustAdd(t, s, NewIssue{Title: "x"})
			if err := tt.run(t, s, c, is); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestListLabelsCounts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	mustRoster(t, s)
	for _, in := range []NewIssue{
		{Title: "a"},
		{Title: "b", Status: StatusWaiting, WaitingOn: []int64{qa}},
		{Title: "c", Status: StatusDone},
		{Title: "e", Status: StatusDoing},
		{Title: "possibility", Status: StatusSomeday},
	} {
		is := mustAdd(t, s, in)
		if err := s.AddLabel(ctx, is.ID, "review"); err != nil {
			t.Fatal(err)
		}
	}
	other := mustAdd(t, s, NewIssue{Title: "d"})
	if err := s.AddLabel(ctx, other.ID, "Alpha"); err != nil {
		t.Fatal(err)
	}

	got, err := s.ListLabels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []LabelCount{{Name: "Alpha", Open: 1}, {Name: "review", Open: 3}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("ListLabels() = %v, want %v", got, want)
	}
}

func TestLabelsInIssueWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	labelNames := func(t *testing.T, s *Store) []string {
		t.Helper()
		all, err := s.ListLabels(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, l := range all {
			out = append(out, l.Name)
		}
		return out
	}

	t.Run("labels with the fields are one changeset and one revision step", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		if err := s.AddLabel(ctx, is.ID, "review"); err != nil {
			t.Fatal(err)
		}
		before := mustGet(t, s, is.ID)
		sets := changesetCount(t, s)

		if _, err := s.UpdateIssue(ctx, is.ID, IssuePatch{
			Status: ptr(StatusDone), AddLabels: []string{"follow-up"}, RemoveLabels: []string{"review"},
		}); err != nil {
			t.Fatal(err)
		}
		got := mustGet(t, s, is.ID)
		if got.Status != StatusDone || !slices.Equal(got.Labels, []string{"follow-up"}) || got.Revision != before.Revision+1 {
			t.Errorf("status %q labels %v revision %d, want done [follow-up] %d", got.Status, got.Labels, got.Revision, before.Revision+1)
		}
		if n := changesetCount(t, s); n != sets+1 {
			t.Fatalf("changesets %d, want %d", n, sets+1)
		}
		cs := history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})
		if want := []ChangeKind{IssueUpdated, LabelAdded, LabelRemoved}; !slices.Equal(kinds(cs[len(cs)-1].Changes), want) {
			t.Errorf("changes = %v, want %v", kinds(cs[len(cs)-1].Changes), want)
		}
	})

	t.Run("labels when adding keep the first spelling and fold the list", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x", Labels: []string{"Review", "review", "billing"}})
		got := mustGet(t, s, is.ID)
		slices.Sort(got.Labels)
		if want := []string{"Review", "billing"}; !slices.Equal(got.Labels, want) {
			t.Errorf("labels = %v, want %v", got.Labels, want)
		}
		cs := history(t, s, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})
		if len(cs) != 1 || !slices.Equal(kinds(cs[0].Changes), []ChangeKind{IssueCreated, LabelAdded, LabelAdded}) {
			t.Errorf("history = %+v, want one changeset of creation and two label additions", cs)
		}
	})

	t.Run("a label only patch advances the revision once", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		got, err := s.UpdateIssue(ctx, is.ID, IssuePatch{AddLabels: []string{"a", "b"}})
		if err != nil {
			t.Fatal(err)
		}
		if got.Revision != is.Revision+1 || len(got.Labels) != 2 {
			t.Errorf("revision %d labels %v, want %d and two labels", got.Revision, got.Labels, is.Revision+1)
		}
	})

	t.Run("a patch that changes nothing stores nothing", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x", Labels: []string{"review"}})
		if err := s.AddLabel(ctx, mustAdd(t, s, NewIssue{Title: "y"}).ID, "billing"); err != nil {
			t.Fatal(err)
		}
		before := mustGet(t, s, is.ID)
		sets := changesetCount(t, s)
		// REVIEW is on the issue already; billing exists but is not on it.
		if _, err := s.UpdateIssue(ctx, is.ID, IssuePatch{AddLabels: []string{"REVIEW"}, RemoveLabels: []string{"billing"}}); err != nil {
			t.Fatal(err)
		}
		if got := mustGet(t, s, is.ID); got.Revision != before.Revision || changesetCount(t, s) != sets {
			t.Errorf("revision %d, changesets %d; want %d and %d", got.Revision, changesetCount(t, s), before.Revision, sets)
		}
	})

	t.Run("a bad name stores nothing", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "keep"})
		sets := changesetCount(t, s)
		_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Title: ptr("new"), AddLabels: []string{"billing", "two\nlines"}})
		if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "add_labels" {
			t.Fatalf("error = %v (field %q), want invalid naming add_labels", err, errs.FieldOf(err))
		}
		if _, msg := errs.Public(err); !strings.Contains(msg, `"two\nlines"`) {
			t.Errorf("message %q does not name the label, quoted", msg)
		}
		if got := mustGet(t, s, is.ID); got.Title != "keep" || got.Revision != is.Revision || len(labelNames(t, s)) != 0 || changesetCount(t, s) != sets {
			t.Errorf("title %q revision %d labels %v changesets %d: the write left something behind", got.Title, got.Revision, labelNames(t, s), changesetCount(t, s))
		}
	})

	t.Run("an unknown label to remove rolls back what the call created", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Status: ptr(StatusDone), AddLabels: []string{"billing"}, RemoveLabels: []string{"nowhere"}})
		if !errors.Is(err, errs.LabelNotFound) || errs.FieldOf(err) != "remove_labels" {
			t.Fatalf("error = %v (field %q), want label_not_found naming remove_labels", err, errs.FieldOf(err))
		}
		if _, msg := errs.Public(err); !strings.Contains(msg, `"nowhere"`) {
			t.Errorf("message %q does not name the label", msg)
		}
		if got := mustGet(t, s, is.ID); got.Status == StatusDone || len(labelNames(t, s)) != 0 {
			t.Errorf("status %q labels %v: the write left something behind", got.Status, labelNames(t, s))
		}
	})

	t.Run("the same name in both lists is refused", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{AddLabels: []string{"Billing"}, RemoveLabels: []string{"billing"}})
		if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "remove_labels" {
			t.Errorf("error = %v (field %q), want invalid naming remove_labels", err, errs.FieldOf(err))
		}
	})

	t.Run("a stale update creates no label", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "x"})
		stale := is.Revision
		mustUpdate(t, s, is.ID, IssuePatch{Title: ptr("moved on")})
		_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{AddLabels: []string{"billing"}, IfRevision: &stale})
		if !errors.Is(err, errs.IssueStale) || len(labelNames(t, s)) != 0 {
			t.Errorf("error = %v, labels %v; want issue_stale and no label", err, labelNames(t, s))
		}
	})

	t.Run("a bad label when adding adds no issue", func(t *testing.T) {
		s, _ := newTestStore(t)
		_, err := s.AddIssue(ctx, NewIssue{Title: "x", Labels: []string{"ok", "bad\nname"}})
		if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "labels" {
			t.Fatalf("error = %v (field %q), want invalid naming labels", err, errs.FieldOf(err))
		}
		if n := count(t, s, `SELECT COUNT(*) FROM issues`); n != 0 || len(labelNames(t, s)) != 0 {
			t.Errorf("issues %d labels %v: the write left something behind", n, labelNames(t, s))
		}
	})
}
