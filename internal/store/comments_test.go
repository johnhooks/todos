package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"todos/internal/errs"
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
