package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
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
	if err := os.WriteFile(path, migrated, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(quiet(), path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { s.Close() })
	c := &clock{t: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	s.now = c.now
	return s, c
}

// Most tests are not about the log; it is tested on its own.
func quiet() context.Context {
	return logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
}

// migrated is a database with every migration applied, built once by TestMain
// and copied for each test: running the migrations is most of a small test's
// time under -race.
var migrated []byte

func TestMain(m *testing.M) {
	var err error
	if migrated, err = migrate(); err != nil {
		fmt.Fprintln(os.Stderr, "building the migrated database:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func migrate() ([]byte, error) {
	dir, err := os.MkdirTemp("", "todos-test-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "todos.db")
	s, err := Open(quiet(), path)
	if err != nil {
		return nil, err
	}
	if err := s.Close(); err != nil {
		return nil, err
	}
	// Closing the last connection checkpoints the WAL into the file; a WAL
	// left behind would hold rows the copy lacks.
	if _, err := os.Stat(path + "-wal"); !errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("WAL left after close")
	}
	return os.ReadFile(path)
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

// The people mustRoster creates, by the ids a fresh store gives them, so a
// table can name them before the store exists. bea is lowercase, so name
// order is seen to ignore case.
const (
	qa int64 = iota + 1
	sam
	alex
	bea
)

func mustRoster(t testing.TB, s *Store) {
	t.Helper()
	for i, name := range []string{"QA", "Sam Lee", "Alex Kim", "bea"} {
		p, err := s.CreatePerson(context.Background(), NewPerson{Name: name})
		if err != nil || p.ID != int64(i+1) {
			t.Fatalf("CreatePerson(%q) = %d, %v; want id %d", name, p.ID, err, i+1)
		}
	}
}

// refIDs returns the ids of people on an issue, in the order given.
func refIDs(refs []PersonRef) []int64 {
	out := []int64{}
	for _, r := range refs {
		out = append(out, r.ID)
	}
	return out
}

// sameIDs reports whether refs are the people want, in that order.
func sameIDs(refs []PersonRef, want ...int64) bool { return slices.Equal(refIDs(refs), want) }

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
