package store

import (
	"context"
	"errors"
	"testing"

	"todos/internal/errs"
	"todos/internal/links"
)

func TestIssueLinks(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		run     func(t *testing.T, s *Store, a, b Issue) error
		wantErr error
	}{
		{
			name: "new link has empty cached state",
			run: func(t *testing.T, s *Store, a, _ Issue) error {
				l, err := s.AddLink(ctx, a.ID, "https://github.com/acme/repo/pull/12")
				if err != nil {
					return err
				}
				got, _ := s.GetIssue(ctx, a.ID)
				if len(got.Links) != 1 {
					t.Fatalf("links = %v", got.Links)
				}
				gl := got.Links[0]
				if gl.ID != l.ID || gl.Kind != links.GitHubPR || gl.Ref != "acme/repo#12" || gl.URL != "https://github.com/acme/repo/pull/12" {
					t.Errorf("link = %+v", gl)
				}
				if gl.Title != "" || gl.State != "" || gl.Detail != "" || !gl.CheckedAt.IsZero() {
					t.Errorf("cached state not empty: %+v", gl)
				}
				return nil
			},
		},
		{
			name: "same ref twice on one issue",
			run: func(t *testing.T, s *Store, a, _ Issue) error {
				if _, err := s.AddLink(ctx, a.ID, "https://github.com/acme/repo/pull/12"); err != nil {
					return err
				}
				_, err := s.AddLink(ctx, a.ID, "https://github.com/Acme/repo/pull/12/files")
				return err
			},
			wantErr: errs.Conflict,
		},
		{
			name: "shared ref on two issues",
			run: func(t *testing.T, s *Store, a, b Issue) error {
				if _, err := s.AddLink(ctx, a.ID, "https://linear.app/acme/issue/ABC-123"); err != nil {
					return err
				}
				_, err := s.AddLink(ctx, b.ID, "https://linear.app/acme/issue/ABC-123/slug")
				return err
			},
		},
		{
			name: "removing a link",
			run: func(t *testing.T, s *Store, a, b Issue) error {
				l, err := s.AddLink(ctx, a.ID, "https://example.com/x")
				if err != nil {
					return err
				}
				if _, err := s.AddLink(ctx, b.ID, "https://example.com/x"); err != nil {
					return err
				}
				if err := s.RemoveLink(ctx, l.ID); err != nil {
					return err
				}
				ga, _ := s.GetIssue(ctx, a.ID)
				gb, _ := s.GetIssue(ctx, b.ID)
				if len(ga.Links) != 0 || len(gb.Links) != 1 {
					t.Errorf("links after remove: a=%v b=%v", ga.Links, gb.Links)
				}
				return nil
			},
		},
		{name: "error on not a link", run: func(t *testing.T, s *Store, a, _ Issue) error {
			_, err := s.AddLink(ctx, a.ID, "see the thing")
			return err
		}, wantErr: errs.Invalid},
		{name: "error on missing issue", run: func(t *testing.T, s *Store, _, _ Issue) error {
			_, err := s.AddLink(ctx, 999, "https://example.com")
			return err
		}, wantErr: errs.NotFound},
		{name: "error on removing a missing link", run: func(t *testing.T, s *Store, _, _ Issue) error { return s.RemoveLink(ctx, 999) }, wantErr: errs.NotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			a := mustAdd(t, s, NewIssue{Title: "a"})
			b := mustAdd(t, s, NewIssue{Title: "b"})
			if err := tt.run(t, s, a, b); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
