package store

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func TestComments(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name    string
		body    string
		wantErr error
	}{
		{name: "adding a comment", body: "PM wants the existing checkout flow"},
		{name: "error on empty comment", body: "  ", wantErr: errs.Invalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			is := mustAdd(t, s, NewIssue{Title: "x", Notes: "original"})
			c.advance(time.Minute)
			_, err := s.AddComment(ctx, is.ID, tt.body)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AddComment() error = %v, wantErr %v", err, tt.wantErr)
			}
			got, _ := s.GetIssue(ctx, is.ID)
			if tt.wantErr != nil {
				if len(got.Comments) != 0 {
					t.Errorf("rejected comment stored")
				}
				return
			}
			if len(got.Comments) != 1 || got.Comments[0].Body != tt.body || !got.Comments[0].CreatedAt.Equal(c.t.Truncate(time.Second)) {
				t.Errorf("comments = %+v", got.Comments)
			}
			if got.Notes != "original" {
				t.Errorf("notes changed to %q", got.Notes)
			}
			if !got.UpdatedAt.After(is.UpdatedAt) {
				t.Error("comment did not move updated_at")
			}
		})
	}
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
		deleted, err := s.DeleteComment(ctx, cm.ID)
		if err != nil {
			t.Fatal(err)
		}
		if deleted != cm {
			t.Errorf("DeleteComment() = %+v, want %+v", deleted, cm)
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
		if _, err := s.DeleteComment(ctx, cm.ID); err != nil {
			t.Fatal(err)
		}
		c.advance(time.Hour)
		restored, err := s.RestoreComment(ctx, cm.ID)
		if err != nil {
			t.Fatal(err)
		}
		if restored != cm {
			t.Errorf("RestoreComment() = %+v, want %+v", restored, cm)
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
		if _, err := s.DeleteComment(ctx, cm.ID); err != nil {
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
		{"purging a live comment", func(s *Store, is Issue, cm Comment) error { return s.PurgeComment(ctx, cm.ID) }, errs.CommentNotDeleted},
		{"restoring a live comment", func(s *Store, is Issue, cm Comment) error { _, err := s.RestoreComment(ctx, cm.ID); return err }, errs.CommentNotDeleted},
		{"deleting a comment twice", func(s *Store, is Issue, cm Comment) error {
			if _, err := s.DeleteComment(ctx, cm.ID); err != nil {
				t.Fatal(err)
			}
			_, err := s.DeleteComment(ctx, cm.ID)
			return err
		}, errs.CommentDeleted},
		{"comment on a deleted issue", func(s *Store, is Issue, cm Comment) error {
			mustDelete(t, s, is.ID)
			_, err := s.DeleteComment(ctx, cm.ID)
			return err
		}, errs.IssueDeleted},
		{"missing comment", func(s *Store, is Issue, cm Comment) error { _, err := s.DeleteComment(ctx, 999); return err }, errs.CommentNotFound},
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

func TestEditComment(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// setup adds a comment attached to a change, through entry point mcp, so
	// an edit can be seen to keep both.
	setup := func(t *testing.T) (*Store, *clock, Issue, Comment) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		updated, err := s.UpdateIssue(WithReason(WithVia(ctx, "mcp:~/Projects/acme"), "shipped"), is.ID,
			IssuePatch{Status: ptr(StatusDone), Comment: ptr("QA on Thursday")})
		if err != nil {
			t.Fatal(err)
		}
		d := mustGet(t, s, is.ID)
		c.advance(time.Hour)
		return s, c, updated, d.Comments[0]
	}

	t.Run("editing a comment", func(t *testing.T) {
		s, c, is, cm := setup(t)
		edited, err := s.EditComment(ctx, cm.ID, CommentPatch{Body: "Dana runs QA on Friday"})
		if err != nil {
			t.Fatal(err)
		}
		got := mustGet(t, s, is.ID).Comments[0]
		if !reflect.DeepEqual(got, edited) {
			t.Errorf("EditComment() = %+v, read back %+v", edited, got)
		}
		if got.Body != "Dana runs QA on Friday" || !got.CreatedAt.Equal(cm.CreatedAt) || !got.EditedAt.Equal(c.t) {
			t.Errorf("comment = %+v, want the new body, added %v and edited %v", got, cm.CreatedAt, c.t)
		}
		if got.Via != cm.Via || !reflect.DeepEqual(got.Change, cm.Change) {
			t.Errorf("entry point or attachment changed: %+v, was %+v", got, cm)
		}
	})

	t.Run("unchanged edit", func(t *testing.T) {
		s, _, is, cm := setup(t)
		before := count(t, s, `SELECT COUNT(*) FROM changesets`)
		if _, err := s.EditComment(ctx, cm.ID, CommentPatch{Body: cm.Body, IfRevision: ptr(is.Revision)}); err != nil {
			t.Fatal(err)
		}
		if got := mustGet(t, s, is.ID); got.Revision != is.Revision || !got.Comments[0].EditedAt.IsZero() {
			t.Errorf("revision %d -> %d, edited %v; want nothing written", is.Revision, got.Revision, got.Comments[0].EditedAt)
		}
		if after := count(t, s, `SELECT COUNT(*) FROM changesets`); after != before {
			t.Errorf("changesets %d -> %d, want none recorded", before, after)
		}
	})

	tests := []struct {
		name      string
		run       func(s *Store, is Issue, cm Comment) error
		wantErr   error
		wantField string
	}{
		{"editing a deleted comment", func(s *Store, is Issue, cm Comment) error {
			if _, err := s.DeleteComment(ctx, cm.ID); err != nil {
				t.Fatal(err)
			}
			_, err := s.EditComment(ctx, cm.ID, CommentPatch{Body: "late"})
			return err
		}, errs.CommentDeleted, ""},
		{"empty edit", func(s *Store, is Issue, cm Comment) error {
			_, err := s.EditComment(ctx, cm.ID, CommentPatch{Body: " \n"})
			return err
		}, errs.Invalid, "body"},
		{"stale edit", func(s *Store, is Issue, cm Comment) error {
			_, err := s.EditComment(ctx, cm.ID, CommentPatch{Body: "late", IfRevision: ptr(is.Revision - 1)})
			return err
		}, errs.IssueStale, "if_revision"},
		{"comment on a deleted issue", func(s *Store, is Issue, cm Comment) error {
			mustDelete(t, s, is.ID)
			_, err := s.EditComment(ctx, cm.ID, CommentPatch{Body: "late"})
			return err
		}, errs.IssueDeleted, ""},
		{"missing comment", func(s *Store, is Issue, cm Comment) error {
			_, err := s.EditComment(ctx, 999, CommentPatch{Body: "late"})
			return err
		}, errs.CommentNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, is, cm := setup(t)
			if err := tt.run(s, is, cm); !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			var body string
			if err := s.db.QueryRow(`SELECT body FROM comments WHERE id = ?`, cm.ID).Scan(&body); err != nil || body != cm.Body {
				t.Errorf("body = %q (%v), want %q unchanged", body, err, cm.Body)
			}
		})
	}
}

func TestUpdateWithComment(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("update with a comment", func(t *testing.T) {
		s, _ := newTestStore(t)
		dana := mustPerson(t, s, NewPerson{Name: "Dana Cole"})
		is := mustAdd(t, s, NewIssue{Title: "a"})
		_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Status: ptr(StatusWaiting), WaitingOn: ptr([]int64{dana.ID}),
			Comment: ptr("Merged; QA runs the test plan next")})
		if err != nil {
			t.Fatal(err)
		}
		got := mustGet(t, s, is.ID)
		if got.Status != StatusWaiting || len(got.Comments) != 1 || got.Comments[0].Body != "Merged; QA runs the test plan next" {
			t.Fatalf("issue = %s with comments %+v", got.Status, got.Comments)
		}
		page, err := s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}, PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		last := page.Items[len(page.Items)-1]
		if !slices.Equal(kinds(last.Changes), []ChangeKind{IssueUpdated, CommentAdded}) {
			t.Errorf("changeset holds %v, want the change and the comment", kinds(last.Changes))
		}
	})

	t.Run("stale update with a comment", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Status: ptr(StatusDone), Comment: ptr("late"), IfRevision: ptr(is.Revision + 1)})
		if !errors.Is(err, errs.IssueStale) {
			t.Fatalf("error = %v, want issue_stale", err)
		}
		if got := mustGet(t, s, is.ID); got.Status != StatusOpen || len(got.Comments) != 0 {
			t.Errorf("issue = %s with comments %+v, want neither change", got.Status, got.Comments)
		}
	})

	t.Run("comment with no field change", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		if _, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Title: ptr("a"), Comment: ptr("Pinged Dana")}); err != nil {
			t.Fatal(err)
		}
		got := mustGet(t, s, is.ID)
		if len(got.Comments) != 1 || got.Comments[0].Change != nil {
			t.Fatalf("comments = %+v, want one with no attached change", got.Comments)
		}
		if got.Title != "a" || got.Status != StatusOpen {
			t.Errorf("fields changed: %+v", got.Issue)
		}
	})

	t.Run("empty comment", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Status: ptr(StatusDone), Comment: ptr(" ")})
		if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "comment" {
			t.Fatalf("error = %v (field %q), want invalid naming comment", err, errs.FieldOf(err))
		}
		if got := mustGet(t, s, is.ID); got.Status != StatusOpen {
			t.Errorf("status = %s, want the update refused whole", got.Status)
		}
	})
}

func TestCommentsReadTogether(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("free and attached comments read together", func(t *testing.T) {
		s, c := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		if _, err := s.AddComment(WithVia(ctx, "cli"), is.ID, "Pinged Sam"); err != nil {
			t.Fatal(err)
		}
		c.advance(time.Minute)
		_, err := s.UpdateIssue(WithReason(WithVia(ctx, "mcp:~/Projects/acme"), "shipped"), is.ID,
			IssuePatch{Status: ptr(StatusDone), Comment: ptr("Released in 2.7.0")})
		if err != nil {
			t.Fatal(err)
		}
		got := mustGet(t, s, is.ID).Comments
		if len(got) != 2 || got[0].Body != "Pinged Sam" || got[1].Body != "Released in 2.7.0" {
			t.Fatalf("comments = %+v, want both oldest first", got)
		}
		if got[0].Via != "cli" || got[0].Change != nil {
			t.Errorf("free comment = %+v, want entry point cli and no change", got[0])
		}
		want := &CommentChange{Reason: "shipped", Fields: map[string]FieldDiff{
			"status":    {"open", "done"},
			"closed_at": {nil, formatTime(c.t)},
		}}
		if got[1].Via != "mcp:~/Projects/acme" || !reflect.DeepEqual(got[1].Change, want) {
			t.Errorf("attached comment = %+v (change %+v), want %+v", got[1], got[1].Change, want)
		}

		// A deleted and restored comment keeps both.
		if _, err := s.DeleteComment(ctx, got[1].ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.RestoreComment(ctx, got[1].ID); err != nil {
			t.Fatal(err)
		}
		if again := mustGet(t, s, is.ID).Comments; !reflect.DeepEqual(again, got) {
			t.Errorf("after restore = %+v, want %+v", again, got)
		}
	})
}

func TestCommentCount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("count leaves out deleted comments", func(t *testing.T) {
		s, _ := newTestStore(t)
		is := mustAdd(t, s, NewIssue{Title: "a"})
		var last Comment
		for _, body := range []string{"one", "two", "three"} {
			var err error
			if last, err = s.AddComment(ctx, is.ID, body); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.DeleteComment(ctx, last.ID); err != nil {
			t.Fatal(err)
		}
		if got := mustGet(t, s, is.ID); got.CommentCount != 2 {
			t.Errorf("read with %d comments, want 2", got.CommentCount)
		}
		page, err := s.ListIssues(ctx, query.View{})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || page.Items[0].CommentCount != 2 {
			t.Errorf("listed %+v, want one issue with 2 comments", page.Items)
		}
	})
}
