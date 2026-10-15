package store

import (
	"context"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"todos/internal/logging"
	"todos/internal/query"
)

// clock is a settable time source for the store.
type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestStore(t *testing.T) (*Store, *clock) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todos.db")
	// Most tests are not about the log; it is tested on its own.
	ctx := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { s.Close() })
	c := &clock{t: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	s.now = c.now
	return s, c
}

func mustAdd(t *testing.T, s *Store, in NewIssue) Issue {
	t.Helper()
	is, err := s.AddIssue(context.Background(), in)
	if err != nil {
		t.Fatalf("AddIssue(%q) error = %v", in.Title, err)
	}
	return is
}

func mustUpdate(t *testing.T, s *Store, id int64, p IssuePatch) Issue {
	t.Helper()
	is, err := s.UpdateIssue(context.Background(), id, p)
	if err != nil {
		t.Fatalf("UpdateIssue(%d) error = %v", id, err)
	}
	return is
}

func mustProject(t *testing.T, s *Store, name string) Project {
	t.Helper()
	p, err := s.CreateProject(context.Background(), NewProject{Name: name})
	if err != nil {
		t.Fatalf("CreateProject(%q) error = %v", name, err)
	}
	return p
}

func ptr[T any](v T) *T { return &v }

func ids(issues []Issue) []int64 {
	out := make([]int64, len(issues))
	for i, is := range issues {
		out[i] = is.ID
	}
	return out
}

// list returns the items of a view holding filters.
func list(ctx context.Context, s *Store, filters ...query.Filter) ([]Issue, error) {
	page, err := s.ListIssues(ctx, query.View{Filters: filters})
	return page.Items, err
}

// everyLive is every status, snoozed or not, of live issues.
var everyLive = []query.Filter{query.IsAny("status", Statuses()), query.IsAny("snoozed", []bool{true, false})}
