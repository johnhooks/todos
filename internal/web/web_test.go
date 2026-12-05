package web

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// day is the date the pages call today.
var day = time.Date(2026, 10, 26, 12, 0, 0, 0, time.Local)

// site is the pages over a fresh store in a temporary file, on day, with its
// log kept.
type site struct {
	t    *testing.T
	path string
	st   *store.Store
	h    http.Handler
	log  *bytes.Buffer
}

func newSite(t *testing.T) *site {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todos.db")
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	s := &site{t: t, path: path, st: st, log: &bytes.Buffer{}}
	s.serve(st)
	return s
}

// serve puts the pages over svc, so a test can wrap the store; preferences
// are always the site's store.
func (s *site) serve(svc store.Service) { s.h = New(svc, s.st, func() time.Time { return day }) }

type answer struct {
	status int
	header http.Header
	body   string
}

func (s *site) do(method, path string) answer {
	s.t.Helper()
	r := httptest.NewRequest(method, path, nil)
	ctx := logging.ContextWithLogger(r.Context(), logging.New(s.log, slog.LevelInfo))
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r.WithContext(ctx))
	return answer{status: w.Code, header: w.Header(), body: w.Body.String()}
}

func (s *site) get(path string) answer { return s.do("GET", path) }

// pick adds an issue picked for today and returns its id.
func (s *site) pick(in store.NewIssue) int64 {
	s.t.Helper()
	in.Today = true
	is, err := s.st.AddIssue(context.Background(), in)
	if err != nil {
		s.t.Fatal(err)
	}
	return is.ID
}

// raw writes rows the store's clock cannot, such as a pick on another day.
func (s *site) raw(stmt string, args ...any) {
	s.t.Helper()
	db, err := sql.Open("sqlite", s.path)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(stmt, args...); err != nil {
		s.t.Fatalf("%s: %v", stmt, err)
	}
}

var rowStart = regexp.MustCompile(`<li class="issue[ "]`)

// rows splits a page into its issue rows, keyed by id.
func rows(body string) map[int64]string {
	out := map[int64]string{}
	for _, row := range rowStart.Split(body, -1)[1:] {
		_, rest, _ := strings.Cut(row, `<span class="issue__id">`)
		id, _, _ := strings.Cut(rest, "<")
		n, _ := strconv.ParseInt(id, 10, 64)
		out[n] = row
	}
	return out
}

func isHTML(a answer) bool { return a.header.Get("Content-Type") == "text/html; charset=utf-8" }

// notFoundPage reports whether a is the pages' 404 for path.
func notFoundPage(a answer, path string) bool {
	return a.status == http.StatusNotFound && isHTML(a) && strings.Contains(a.body, "Nothing is at "+path+".")
}

func TestPageErrors(t *testing.T) {
	t.Parallel()

	t.Run("Path that is not a page", func(t *testing.T) {
		if a := newSite(t).get("/nowhere"); !notFoundPage(a, "/nowhere") || strings.Count(a.body, "<main") != 1 || strings.Contains(a.body, `class="shell-menu"`) {
			t.Errorf("answered %d %q: %s", a.status, a.header.Get("Content-Type"), a.body)
		}
	})

	t.Run("Wrong method on a page", func(t *testing.T) {
		a := newSite(t).do("POST", "/today")
		if a.status != http.StatusMethodNotAllowed || !isHTML(a) || a.header.Get("Allow") != "GET, HEAD" {
			t.Errorf("answered %d %q, Allow %q: %s", a.status, a.header.Get("Content-Type"), a.header.Get("Allow"), a.body)
		}
	})

	t.Run("Failure reading Today", func(t *testing.T) {
		s := newSite(t)
		s.serve(brokenService{s.st})
		a := s.get("/today")
		if a.status != http.StatusInternalServerError || !isHTML(a) || !strings.Contains(a.body, "Something went wrong") ||
			strings.Contains(a.body, "disk on fire") {
			t.Errorf("answered %d: %s", a.status, a.body)
		}
		if !strings.Contains(s.log.String(), "disk on fire") {
			t.Errorf("cause not logged:\n%s", s.log)
		}
	})
}

// brokenService fails listing issues with an unexpected error.
type brokenService struct{ store.Service }

// refusingService refuses every issue update with err, for refusals the store
// cannot be made to give on a page's route.
type refusingService struct {
	store.Service
	err error
}

func (r refusingService) UpdateIssue(context.Context, int64, store.IssuePatch) (store.Issue, error) {
	return store.Issue{}, r.err
}

// TestRefusalStatus checks that a page answers a store refusal with the status
// its code's kind sets, as a problem and not a failure, and keeps the
// not-found page for the issue in the path.
func TestRefusalStatus(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		err    error
		status int
		shown  string
	}{
		{"stale", errs.NewField(errs.IssueStale, "if_revision", "Issue 1 has changed since it was read."), http.StatusConflict, "if_revision: Issue 1 has changed since it was read."},
		{"another issue deleted", errs.NewField(errs.IssueDeleted, "parent_id", "Parent issue 2 is deleted."), http.StatusConflict, "parent_id: Parent issue 2 is deleted."},
		{"the issue deleted", errs.New(errs.IssueDeleted, "Issue 1 is deleted."), http.StatusNotFound, "Nothing is at /issues/1/status."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newSite(t)
			s.serve(refusingService{s.st, tt.err})
			a := s.post("/issues/1/status", url.Values{"status": {"open"}})
			if a.status != tt.status || !isHTML(a) || !strings.Contains(a.body, tt.shown) {
				t.Errorf("answered %d: %s", a.status, a.body)
			}
			if strings.Contains(s.log.String(), "page failed") {
				t.Errorf("a refusal logged as a failure:\n%s", s.log)
			}
		})
	}
}

func (brokenService) ListIssues(context.Context, query.View) (query.Page[store.Issue], error) {
	return query.Page[store.Issue]{}, errs.Unexpected(errors.New("disk on fire"))
}

func TestStylesheet(t *testing.T) {
	t.Parallel()
	s := newSite(t)

	t.Run("Stylesheet served", func(t *testing.T) {
		_, rest, _ := strings.Cut(s.get("/today").body, `<link rel="stylesheet" href="`)
		href, _, _ := strings.Cut(rest, `"`)
		if href == "" {
			t.Fatal("Today links no stylesheet")
		}
		if a := s.get(href); a.status != http.StatusOK || a.header.Get("Content-Type") != "text/css; charset=utf-8" {
			t.Errorf("%s answered %d %q", href, a.status, a.header.Get("Content-Type"))
		}
	})

	t.Run("Asset that does not exist", func(t *testing.T) {
		for _, tt := range []struct{ path, shown string }{
			{"/assets/", "/assets/"},
			{"/assets/missing.css", "/assets/missing.css"},
			// Reaches the asset route as ".", the directory itself.
			{"/assets/%2e", "/assets/."},
		} {
			if a := s.get(tt.path); !notFoundPage(a, tt.shown) {
				t.Errorf("%s answered %d %q: %s", tt.path, a.status, a.header.Get("Content-Type"), a.body)
			}
		}
	})
}
