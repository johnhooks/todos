package cli

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// serveFile starts an API server over a database at path and returns its
// address. wrap, when given, changes the service the server runs.
func serveFile(t *testing.T, path string, wrap func(store.Service) store.Service) string {
	t.Helper()
	quiet := logging.ContextWithLogger(context.Background(), slog.New(slog.DiscardHandler))
	st, err := store.Open(quiet, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	var svc store.Service = st
	if wrap != nil {
		svc = wrap(st)
	}
	srv := httptest.NewUnstartedServer(httpapi.NewServer(svc, st.SchemaVersion))
	srv.Config.BaseContext = func(net.Listener) context.Context { return quiet }
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestCommandAgainstAServer(t *testing.T) {
	localOnly(t, "it compares a local run with one against its own server")
	newDB(t)
	local := mustRun(t, "add", "Reply on ABC-123", "--due", "2026-10-20")

	serverDB := filepath.Join(t.TempDir(), "server.db")
	addr := serveFile(t, serverDB, nil)
	unused := newDB(t)
	t.Setenv("TODOS_SERVER", addr)
	remote := mustRun(t, "add", "Reply on ABC-123", "--due", "2026-10-20")
	if remote.stdout != local.stdout {
		t.Errorf("against a server printed\n%s\nlocally\n%s", remote.stdout, local.stdout)
	}
	if _, err := os.Stat(unused); err == nil {
		t.Error("a database file was opened")
	}

	st, err := store.Open(context.Background(), serverDB)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h, err := st.History(context.Background(), query.View{})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Items) != 1 || h.Items[0].Via != "cli" {
		t.Errorf("history = %+v, want one changeset from cli", h.Items)
	}
}

func TestPlainHTTPToAnotherMachine(t *testing.T) {
	newDB(t)
	t.Setenv("TODOS_SERVER", "http://example.com:8090")
	r := run(t, "list")
	if r.code != 1 || !strings.Contains(r.stderr, "https") {
		t.Errorf("exit %d, stderr %q; want 1 saying it must be https", r.code, r.stderr)
	}
	t.Setenv("TODOS_SERVER", "ftp://127.0.0.1:8090")
	if r := run(t, "list"); r.code != 1 || !strings.Contains(r.stderr, "TODOS_SERVER") {
		t.Errorf("ftp: exit %d, stderr %q", r.code, r.stderr)
	}
}

// failingReads is a Service whose reads of an issue fail unexpectedly.
type failingReads struct{ store.Service }

func (failingReads) GetIssue(context.Context, int64) (store.IssueDetail, error) {
	return store.IssueDetail{}, errs.Unexpected(os.ErrPermission)
}

func TestInternalFailureOnTheServer(t *testing.T) {
	newDB(t)
	addr := serveFile(t, filepath.Join(t.TempDir(), "server.db"), func(s store.Service) store.Service { return failingReads{s} })
	t.Setenv("TODOS_SERVER", addr)
	r := run(t, "show", "1")
	if r.code != 1 || !strings.Contains(r.stderr, "Something went wrong.") || !strings.Contains(r.stderr, "the server's log") {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
	if strings.Contains(r.stderr, "permission") {
		t.Errorf("the cause reached the user: %q", r.stderr)
	}
}

func TestServerNotReachable(t *testing.T) {
	path := newDB(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := "http://" + ln.Addr().String()
	ln.Close()
	t.Setenv("TODOS_SERVER", addr)
	var logged bytes.Buffer
	ctx := logging.ContextWithLogger(context.Background(), logging.New(&logged, slog.LevelInfo))
	r := runWith(t, ctx, "", time.Now, "project", "show", "Launch")
	want := filepath.Join(filepath.Dir(path), "todos.log")
	if r.code != 1 || !strings.Contains(r.stderr, "Something went wrong.") || !strings.Contains(r.stderr, want) {
		t.Errorf("exit %d, stderr %q; want the local log %s", r.code, r.stderr, want)
	}
	if !strings.Contains(logged.String(), "server request failed") || !strings.Contains(logged.String(), "project_by_name") {
		t.Errorf("the failure was not logged:\n%s", logged.String())
	}
	if strings.Contains(logged.String(), "Launch") {
		t.Errorf("the log holds the project's name:\n%s", logged.String())
	}
}
