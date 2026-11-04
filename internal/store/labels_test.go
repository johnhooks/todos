package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"todos/internal/errs"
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
