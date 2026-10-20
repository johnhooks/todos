package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/links"
	"todos/internal/query"
)

func TestIssueLinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	refs := func(t *testing.T, s *Store, id int64) []string {
		t.Helper()
		var out []string
		for _, l := range mustGet(t, s, id).Links {
			out = append(out, l.Ref)
		}
		return out
	}

	tests := []struct {
		name      string
		run       func(t *testing.T, s *Store, c *clock, a, b Issue) error
		wantErr   error
		wantField string
		wantMsg   string
	}{
		{
			name: "new link has empty cached state",
			run: func(t *testing.T, s *Store, c *clock, a, _ Issue) error {
				c.advance(time.Hour)
				l, err := s.AddLink(ctx, a.ID, "https://github.com/acme/repo/pull/12")
				if err != nil {
					return err
				}
				got := mustGet(t, s, a.ID)
				if !got.UpdatedAt.Equal(c.t) {
					t.Errorf("updated at %v, want %v", got.UpdatedAt, c.t)
				}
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
			run: func(t *testing.T, s *Store, _ *clock, a, _ Issue) error {
				if _, err := s.AddLink(ctx, a.ID, "https://github.com/acme/repo/pull/12"); err != nil {
					return err
				}
				_, err := s.AddLink(ctx, a.ID, "https://github.com/Acme/repo/pull/12/files")
				return err
			},
			wantErr:   errs.LinkExists,
			wantField: "url",
		},
		{
			name: "shared ref on two issues",
			run: func(t *testing.T, s *Store, _ *clock, a, b Issue) error {
				if _, err := s.AddLink(ctx, a.ID, "https://linear.app/acme/issue/ABC-123"); err != nil {
					return err
				}
				_, err := s.AddLink(ctx, b.ID, "https://linear.app/acme/issue/ABC-123/slug")
				return err
			},
		},
		{
			name: "link on a done issue",
			run: func(t *testing.T, s *Store, _ *clock, a, _ Issue) error {
				mustUpdate(t, s, a.ID, IssuePatch{Status: ptr(StatusDone)})
				if _, err := s.AddLink(ctx, a.ID, "https://github.com/acme/repo/pull/12"); err != nil {
					return err
				}
				if got := mustGet(t, s, a.ID); got.Status != StatusDone || len(got.Links) != 1 {
					t.Errorf("issue = %s with %d links, want done with 1", got.Status, len(got.Links))
				}
				return nil
			},
		},
		{
			name: "remove by ref",
			run: func(t *testing.T, s *Store, c *clock, a, b Issue) error {
				for _, id := range []int64{a.ID, b.ID} {
					if _, err := s.AddLink(ctx, id, "https://github.com/acme/repo/pull/12"); err != nil {
						return err
					}
				}
				c.advance(time.Hour)
				l, err := s.RemoveLink(ctx, a.ID, "acme/repo#12")
				if err != nil {
					return err
				}
				if got := mustGet(t, s, a.ID).UpdatedAt; !got.Equal(c.t) {
					t.Errorf("updated at %v, want %v", got, c.t)
				}
				if l.IssueID != a.ID || l.Ref != "acme/repo#12" || l.URL != "https://github.com/acme/repo/pull/12" {
					t.Errorf("removed = %+v", l)
				}
				if ga, gb := refs(t, s, a.ID), refs(t, s, b.ID); len(ga) != 0 || len(gb) != 1 {
					t.Errorf("links after remove: a=%v b=%v", ga, gb)
				}
				return nil
			},
		},
		{
			name: "remove by url",
			run: func(t *testing.T, s *Store, _ *clock, a, _ Issue) error {
				if _, err := s.AddLink(ctx, a.ID, "https://example.com/x#top"); err != nil {
					return err
				}
				_, err := s.RemoveLink(ctx, a.ID, "https://example.com/x")
				if got := refs(t, s, a.ID); len(got) != 0 {
					t.Errorf("links after remove = %v", got)
				}
				return err
			},
		},
		{
			name: "typed linear key in lower case",
			run: func(t *testing.T, s *Store, _ *clock, a, _ Issue) error {
				if _, err := s.AddLink(ctx, a.ID, "https://linear.app/acme/issue/ABC-123"); err != nil {
					return err
				}
				_, err := s.RemoveLink(ctx, a.ID, "abc-123")
				if got := refs(t, s, a.ID); len(got) != 0 {
					t.Errorf("links after remove = %v", got)
				}
				return err
			},
		},
		{
			name: "error on removing a link the issue lacks",
			run: func(t *testing.T, s *Store, _ *clock, a, b Issue) error {
				if _, err := s.AddLink(ctx, b.ID, "https://linear.app/acme/issue/ABC-123"); err != nil {
					return err
				}
				_, err := s.RemoveLink(ctx, a.ID, "ABC-123")
				return err
			},
			wantErr: errs.LinkNotFound,
			wantMsg: "Issue 1 has no link to ABC-123.",
		},
		{name: "error on not a link", run: func(t *testing.T, s *Store, _ *clock, a, _ Issue) error {
			_, err := s.AddLink(ctx, a.ID, "see the thing")
			return err
		}, wantErr: errs.Invalid, wantField: "url", wantMsg: `Link "see the thing" is not a URL or an absolute path.`},
		{name: "error on control character is quoted", run: func(t *testing.T, s *Store, _ *clock, a, _ Issue) error {
			_, err := s.AddLink(ctx, a.ID, "/notes/a\nb.md")
			return err
		}, wantErr: errs.Invalid, wantField: "url", wantMsg: `Link "/notes/a\nb.md" is not a URL or an absolute path.`},
		{name: "error on missing issue", run: func(t *testing.T, s *Store, _ *clock, _, _ Issue) error {
			_, err := s.AddLink(ctx, 999, "https://example.com")
			return err
		}, wantErr: errs.IssueNotFound},
		{name: "link on a missing issue", run: func(t *testing.T, s *Store, _ *clock, _, _ Issue) error {
			_, err := s.RemoveLink(ctx, 999, "ABC-123")
			return err
		}, wantErr: errs.IssueNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			a := mustAdd(t, s, NewIssue{Title: "a"})
			b := mustAdd(t, s, NewIssue{Title: "b"})
			err := tt.run(t, s, c, a, b)
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if tt.wantMsg != "" && err.Error() != tt.wantMsg {
				t.Errorf("message = %q, want %q", err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestAddIssueWithLinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pr, ticket := "https://github.com/acme/repo/pull/12", "https://linear.app/acme/issue/ABC-123"

	tests := []struct {
		name     string
		links    []string
		wantRefs []string
		wantErr  error
		wantMsg  string
	}{
		{name: "links with a new issue", links: []string{pr, ticket}, wantRefs: []string{"acme/repo#12", "ABC-123"}},
		{name: "error on bad link with a new issue", links: []string{pr, "see the thing"}, wantErr: errs.Invalid,
			wantMsg: `Link "see the thing" is not a URL or an absolute path.`},
		{name: "error on two links with the same ref", links: []string{pr, "https://github.com/Acme/Repo/pull/012/files"}, wantErr: errs.Invalid,
			wantMsg: "Two links name acme/repo#12."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			is, err := s.AddIssue(ctx, NewIssue{Title: "Review acme/repo#12", Links: tt.links})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if f := errs.FieldOf(err); f != "url" {
					t.Errorf("field = %q, want url", f)
				}
				if err.Error() != tt.wantMsg {
					t.Errorf("message = %q, want %q", err.Error(), tt.wantMsg)
				}
				for _, table := range []string{"issues", "links", "changesets"} {
					if n := count(t, s, `SELECT COUNT(*) FROM `+table); n != 0 {
						t.Errorf("%s holds %d rows, want none", table, n)
					}
				}
				return
			}
			var got []string
			for _, l := range mustGet(t, s, is.ID).Links {
				got = append(got, l.Ref)
			}
			if fmt.Sprint(got) != fmt.Sprint(tt.wantRefs) {
				t.Errorf("refs = %v, want %v", got, tt.wantRefs)
			}
			h, err := s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})
			if err != nil {
				t.Fatal(err)
			}
			if len(h.Items) != 1 {
				t.Fatalf("changesets = %d, want 1", len(h.Items))
			}
			var kinds []ChangeKind
			for _, c := range h.Items[0].Changes {
				kinds = append(kinds, c.Kind)
			}
			if want := []ChangeKind{IssueCreated, LinkAdded, LinkAdded}; fmt.Sprint(kinds) != fmt.Sprint(want) {
				t.Errorf("changes = %v, want %v", kinds, want)
			}
		})
	}
}
