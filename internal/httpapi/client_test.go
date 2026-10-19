package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// TestClientRefusesInvalidUTF8 checks that text JSON cannot carry is refused
// before it is sent, naming the field, rather than changed on the way.
func TestClientRefusesInvalidUTF8(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	var requests atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		a.srv.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = c.AddIssue(ctx, store.NewIssue{Title: "a\xcd"})
	if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "title" {
		t.Errorf("AddIssue error = %v, want invalid naming title", err)
	}
	_, err = c.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("person", "\xcd")}})
	if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "view" {
		t.Errorf("ListIssues error = %v, want invalid naming view", err)
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests were sent", n)
	}
}

func TestNewClientRefusesOtherAddresses(t *testing.T) {
	t.Parallel()
	for _, ok := range []string{"http://127.0.0.1:8090", "http://localhost:8090/", "https://todos.example.com"} {
		if _, err := NewClient(ok); err != nil {
			t.Errorf("NewClient(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"http://example.com", "ftp://127.0.0.1", "127.0.0.1:8090", "", "https://"} {
		if _, err := NewClient(bad); !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "TODOS_SERVER" {
			t.Errorf("NewClient(%q) error = %v, want invalid naming TODOS_SERVER", bad, err)
		}
	}
}

// TestClientDotNames checks that a label or project named . or .. reaches its
// own route; cleaned away as a dot segment, removing the label once deleted
// the issue instead.
func TestClientDotNames(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	srv := httptest.NewServer(a.srv)
	t.Cleanup(srv.Close)
	c, err := NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	is, err := c.AddIssue(ctx, store.NewIssue{Title: "x"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".", ".."} {
		if err := c.AddLabel(ctx, is.ID, name); err != nil {
			t.Errorf("AddLabel(%q) = %v", name, err)
		}
		if err := c.RemoveLabel(ctx, is.ID, name); err != nil {
			t.Errorf("RemoveLabel(%q) = %v", name, err)
		}
		p, err := c.CreateProject(ctx, store.NewProject{Name: name})
		if err != nil {
			t.Fatalf("CreateProject(%q) = %v", name, err)
		}
		if got, err := c.ProjectByName(ctx, name); err != nil || got.ID != p.ID {
			t.Errorf("ProjectByName(%q) = %d, %v; want %d", name, got.ID, err, p.ID)
		}
	}
	d, err := a.st.GetIssue(ctx, is.ID)
	if err != nil || !d.DeletedAt.IsZero() || len(d.Labels) != 0 {
		t.Errorf("issue after the label changes = %+v, %v", d.Issue, err)
	}
}

// TestClientRefusesRedirects checks that a redirect is an error and is not
// followed, so a write is never replayed on another path.
func TestClientRefusesRedirects(t *testing.T) {
	t.Parallel()
	var followed atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			followed.Add(1)
			return
		}
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	}))
	t.Cleanup(srv.Close)
	c, err := NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteIssue(context.Background(), 1); err == nil || errs.CodeOf(err) != errs.CodeInternal || errors.Is(err, ErrServer) {
		t.Errorf("DeleteIssue error = %v, want an unexpected error", err)
	}
	if n := followed.Load(); n != 0 {
		t.Errorf("the redirect was followed %d times", n)
	}
}

// TestClientLogsFailuresOnly checks that a request is logged only when it
// fails without the server's answer, as the store logs only its failures.
func TestClientLogsFailuresOnly(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	srv := httptest.NewServer(a.srv)
	c, err := NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	ctx := logging.ContextWithLogger(context.Background(), logging.New(&log, slog.LevelInfo))
	if _, err := c.AddIssue(ctx, store.NewIssue{Title: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetIssue(ctx, 404); !errors.Is(err, errs.NotFound) {
		t.Fatalf("GetIssue error = %v", err)
	}
	if log.Len() != 0 {
		t.Errorf("logged a success or the server's refusal:\n%s", log.String())
	}
	srv.Close()
	if _, err := c.GetIssue(ctx, 1); errs.CodeOf(err) != errs.CodeInternal {
		t.Fatalf("GetIssue error = %v", err)
	}
	if !strings.Contains(log.String(), `"op":"get_issue"`) {
		t.Errorf("an unreachable server was not logged:\n%s", log.String())
	}
}
