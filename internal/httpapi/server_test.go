package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	jsonv2 "encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
	"todos/internal/web"
)

// api is a server over a fresh store in a temporary file, with the pages
// mounted as todos serve mounts them and its log kept.
type api struct {
	t    *testing.T
	path string
	st   *store.Store
	srv  *Server
	log  *bytes.Buffer
}

func newAPI(t *testing.T) *api {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todos.db")
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	srv := NewServer(st, st.SchemaVersion)
	srv.Mount("/", web.New(st, time.Now))
	return &api{t: t, path: path, st: st, srv: srv, log: &bytes.Buffer{}}
}

// raw writes rows the way a database from before the text rules may hold
// them, bypassing the store's checks.
func (a *api) raw(stmts ...string) {
	a.t.Helper()
	db, err := sql.Open("sqlite", a.path)
	if err != nil {
		a.t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			a.t.Fatalf("%s: %v", q, err)
		}
	}
}

type reply struct {
	status int
	header http.Header
	body   map[string]any
	list   []any
	raw    string
}

// field reads a nested value, such as "error.field" or "items".
func (r reply) field(path string) any {
	var v any = r.body
	for _, key := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[key]
	}
	return v
}

// serve sends a request as a local client would, logging to a.log.
func (a *api) serve(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "127.0.0.1:8090"
	ctx := logging.ContextWithLogger(req.Context(), logging.New(a.log, slog.LevelInfo))
	rec := httptest.NewRecorder()
	a.srv.ServeHTTP(rec, req.WithContext(ctx))
	return rec
}

func (a *api) do(method, path, body string) reply {
	a.t.Helper()
	rec := a.serve(method, path, body)
	r := reply{status: rec.Code, header: rec.Header(), raw: rec.Body.String()}
	if strings.HasPrefix(strings.TrimSpace(r.raw), "[") {
		_ = jsonv2.Unmarshal(rec.Body.Bytes(), &r.list)
	} else if r.raw != "" {
		if err := jsonv2.Unmarshal(rec.Body.Bytes(), &r.body); err != nil {
			a.t.Fatalf("%s %s answered %d with a body that is not JSON: %q", method, path, rec.Code, r.raw)
		}
	}
	return r
}

// add makes an issue and returns its id.
func (a *api) add(body string) int64 {
	a.t.Helper()
	r := a.do("POST", "/api/issues", body)
	if r.status != http.StatusCreated {
		a.t.Fatalf("adding %s answered %d: %s", body, r.status, r.raw)
	}
	return int64(r.body["id"].(float64))
}

// person makes a person and returns their id.
func (a *api) person(name string) int64 {
	a.t.Helper()
	r := a.do("POST", "/api/people", `{"name":"`+name+`"}`)
	if r.status != http.StatusCreated {
		a.t.Fatalf("adding person %s answered %d: %s", name, r.status, r.raw)
	}
	return int64(r.body["id"].(float64))
}

func q(v string) string { return "?view=" + url.QueryEscape(v) }

// route is one request and the answer it should get.
type route struct {
	method, path, body string
	want               int
	check              func(t *testing.T, r reply)
}

// checkRoutes sends each request in turn, so a later one sees what an earlier
// one changed.
func checkRoutes(t *testing.T, a *api, routes []route) {
	t.Helper()
	for _, tt := range routes {
		r := a.do(tt.method, tt.path, tt.body)
		if r.status != tt.want {
			t.Errorf("%s %s answered %d, want %d: %s", tt.method, tt.path, r.status, tt.want, r.raw)
			continue
		}
		if tt.check != nil {
			tt.check(t, r)
		}
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestRequests(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.add(`{"title":"one"}`)

	t.Run("other query parameter and repeated view", func(t *testing.T) {
		if r := a.do("GET", "/api/issues?status=done", ""); r.status != 400 || r.field("error.field") != "status" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if r := a.do("GET", "/api/issues"+q(`{}`)+"&view=%7B%7D", ""); r.status != 400 || r.field("error.field") != "view" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
		if r := a.do("GET", "/api/issues"+q(`{"per_page":2,"per_page":3}`), ""); r.status != 400 || r.field("error.field") != "per_page" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})

	t.Run("path ids", func(t *testing.T) {
		if r := a.do("GET", "/api/issues/0x10", ""); r.status != 400 || r.field("error.field") != "id" {
			t.Errorf("id: reply = %d %s", r.status, r.raw)
		}
		if r := a.do("DELETE", "/api/issues/1/relations/0x2", ""); r.status != 400 || r.field("error.field") != "other" {
			t.Errorf("other: reply = %d %s", r.status, r.raw)
		}
	})
}

func TestErrors(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	for path, method := range map[string]string{"/healthz": "POST", "/api/issues/1": "PUT"} {
		r := a.do(method, path, "")
		if r.status != http.StatusMethodNotAllowed || r.field("error.code") != "method_not_allowed" {
			t.Errorf("%s %s answered %d %s, want 405 invalid", method, path, r.status, r.raw)
		}
		if allow := r.header.Get("Allow"); allow == "" || strings.Contains(allow, method) {
			t.Errorf("%s %s: Allow = %q", method, path, allow)
		}
	}
	for _, path := range []string{"/api/labels", "/healthz"} {
		if allow := a.do("POST", path, "").header.Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("Allow on %s = %q, want GET, HEAD", path, allow)
		}
	}
	r := a.do("POST", "/api/issues", `{"title":" "}`)
	if r.status != 400 || r.field("error.code") != "invalid" || r.field("error.field") != "title" || r.field("error.message") != "Title is required." {
		t.Errorf("store rule: %d %s", r.status, r.raw)
	}
	if r := a.do("PATCH", "/api/issues/1", `{"notes":"`+strings.Repeat("a", maxBody)+`"}`); r.status != http.StatusRequestEntityTooLarge || r.field("error.code") != "too_large" {
		t.Errorf("large body: %d", r.status)
	}
	r = a.do("GET", "/api/issues"+q(`{"filters":[{"field":"status","operator":"is","value":"open"},{"field":"priority","operator":"is","value":"critical"}]}`), "")
	if r.status != 400 || r.field("error.field") != "filters[1]" || !strings.HasPrefix(r.field("error.message").(string), "Filter 2:") ||
		r.field("error.filter.index").(float64) != 1 || strings.HasPrefix(r.field("error.filter.detail").(string), "Filter") {
		t.Errorf("filter error: %d %s", r.status, r.raw)
	}
	if r := a.do("GET", "/api/nowhere", ""); r.field("error.filter") != nil {
		t.Errorf("filter set on another error: %s", r.raw)
	}

	t.Run("unknown path", func(t *testing.T) {
		if r := a.do("GET", "/api/nowhere", ""); r.status != 404 || r.field("error.code") != "not_found" ||
			!strings.Contains(r.field("error.message").(string), "/api/nowhere") {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})

	t.Run("missing record and missing path", func(t *testing.T) {
		if r := a.do("GET", "/api/issues/99", ""); r.status != 404 || r.field("error.code") != "issue_not_found" {
			t.Errorf("missing record: %d %s", r.status, r.raw)
		}
		if r := a.do("GET", "/api/nothing", ""); r.status != 404 || r.field("error.code") != "not_found" {
			t.Errorf("missing path: %d %s", r.status, r.raw)
		}
	})

	t.Run("path outside the API", func(t *testing.T) {
		rec := a.serve("GET", "/nowhere", "")
		if rec.Code != 404 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
			t.Errorf("answered %d %q: %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
		}
	})

	t.Run("deleted record", func(t *testing.T) {
		id := a.add(`{"title":"gone"}`)
		if r := a.do("DELETE", "/api/issues/"+itoa(id), ""); r.status != 200 {
			t.Fatalf("delete: %d %s", r.status, r.raw)
		}
		if r := a.do("POST", "/api/issues/"+itoa(id)+"/comments", `{"body":"late"}`); r.status != 409 || r.field("error.code") != "issue_deleted" {
			t.Errorf("comment on a deleted issue: %d %s", r.status, r.raw)
		}
	})
}

// TestEveryCodeHasAStatus fails when a code is added whose kind has no
// status, which would answer 500. internal is meant to; the others arise
// only outside a request.
func TestEveryCodeHasAStatus(t *testing.T) {
	t.Parallel()
	outside := []errs.Code{errs.Internal, errs.Usage, errs.AddressInUse, errs.UpgradeNeeded}
	for _, code := range errs.Codes {
		if !slices.Contains(outside, code) && status(code) == http.StatusInternalServerError {
			t.Errorf("%s answers 500", code)
		}
	}
}

// TestInvalidUTF8Answers checks that an answer stays JSON when a message
// echoes invalid UTF-8 from the request, or a row stored before text was
// checked holds it.
// TestLocalRequestProtection checks the Host and cross-origin refusals, which
// come before any store operation.
func TestLocalRequestProtection(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	issues := func() int {
		p, err := a.st.ListIssues(context.Background(), query.View{})
		if err != nil {
			t.Fatal(err)
		}
		return p.Total
	}
	for _, tt := range []struct {
		name, host, site, method string
		want                     int
	}{
		{"cli", "127.0.0.1:8090", "", "POST", 201},
		{"localhost", "localhost:8090", "", "POST", 201},
		{"ipv6", "[::1]:8090", "", "POST", 201},
		{"localhost without port", "localhost", "", "POST", 201},
		{"malformed host", "localhost:bad", "", "POST", 403},
		{"untrusted host write", "untrusted.example:8090", "same-origin", "POST", 403},
		{"untrusted host read", "untrusted.example:8090", "same-origin", "GET", 403},
		{"cross-site write", "127.0.0.1:8090", "cross-site", "POST", 403},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before := issues()
			r := httptest.NewRequest(tt.method, "http://127.0.0.1:8090/api/issues", strings.NewReader(`{"title":"probe"}`))
			r.Host = tt.host
			// Forwarded headers cannot override the Host check.
			r.Header.Set("X-Forwarded-Host", "localhost:8090")
			r.Header.Set("Sec-Fetch-Site", tt.site)
			r.Header.Set("Content-Type", "text/plain")
			w := httptest.NewRecorder()
			a.srv.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Fatalf("status = %d %s, want %d", w.Code, w.Body, tt.want)
			}
			if tt.want == 403 && (!strings.Contains(w.Body.String(), `"code":"forbidden"`) || issues() != before) {
				t.Errorf("refusal = %s, issues %d to %d", w.Body, before, issues())
			}
		})
	}
}

// TestCrossOriginPurge checks a write with no body, from another origin known
// only by its Origin header.
func TestCrossOriginPurge(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	id := a.add(`{"title":"keep"}`)
	a.do("DELETE", "/api/issues/"+itoa(id), "")
	r := httptest.NewRequest("POST", "http://localhost:8090/api/issues/"+itoa(id)+"/purge", nil)
	r.Header.Set("Origin", "https://untrusted.example")
	w := httptest.NewRecorder()
	a.srv.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Errorf("purge status = %d, want 403", w.Code)
	}
	if _, err := a.st.GetIssue(context.Background(), id); err != nil {
		t.Errorf("issue was purged: %v", err)
	}
}

// TestMountedHandler checks that a handler mounted beside the routes, as MCP
// is, gets the same refusals and request log.
func TestMountedHandler(t *testing.T) {
	t.Parallel()
	t.Run("behind the server's protection", func(t *testing.T) {
		a := newAPI(t)
		reached := 0
		a.srv.Mount("/mcp", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			reached++
			w.WriteHeader(http.StatusAccepted)
		}))
		for _, tt := range []struct {
			name, host, site string
			want             int
		}{
			{"local", "127.0.0.1:8090", "", 202},
			{"rebound host", "untrusted.example", "", 403},
			{"cross-site", "127.0.0.1:8090", "cross-site", 403},
		} {
			r := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{}`))
			r.Host = tt.host
			r.Header.Set("Sec-Fetch-Site", tt.site)
			ctx := logging.ContextWithLogger(r.Context(), logging.New(a.log, slog.LevelInfo))
			w := httptest.NewRecorder()
			a.srv.ServeHTTP(w, r.WithContext(ctx))
			if w.Code != tt.want {
				t.Errorf("%s: status = %d %s, want %d", tt.name, w.Code, w.Body, tt.want)
			}
		}
		if reached != 1 {
			t.Errorf("the handler ran %d times, want only for the local request", reached)
		}
		if n := strings.Count(a.log.String(), `"route":"/mcp"`); n != 3 {
			t.Errorf("logged %d requests for /mcp, want 3:\n%s", n, a.log)
		}
	})
}

func TestInvalidUTF8Answers(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	id := a.add(`{"title":"x"}`)
	a.raw(`UPDATE issues SET title = CAST(X'61FF62' AS TEXT) WHERE id = ` + itoa(id))
	for _, tt := range []struct {
		path string
		want int
	}{
		{"/api/%ff", 404},
		{"/api/issues?%ff=1", 400},
		{"/api/labels?%ff=1", 400},
		{"/api/issues/" + itoa(id), 200},
		{"/api/issues", 200},
	} {
		if r := a.do("GET", tt.path, ""); r.status != tt.want {
			t.Errorf("%s answered %d, want %d: %s", tt.path, r.status, tt.want, r.raw)
		}
	}
	if r := a.do("GET", "/api/issues/"+itoa(id), ""); r.field("title") != "a\uFFFDb" {
		t.Errorf("title = %q", r.field("title"))
	}
}

// TestTooLargeClosesConnection checks that the server closes the connection
// after refusing a body too large, rather than reading the rest of it.
func TestTooLargeClosesConnection(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	srv := httptest.NewServer(a.srv)
	t.Cleanup(srv.Close)
	body := strings.NewReader(`{"notes":"` + strings.Repeat("a", maxBody) + `"}`)
	req, err := http.NewRequest(http.MethodPatch, srv.URL+"/api/issues/1", body)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge || !resp.Close {
		t.Errorf("answered %d with Connection: close %v, want 413 and true", resp.StatusCode, resp.Close)
	}
}

func TestInternalFailure(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.srv = NewServer(brokenService{a.st}, func(context.Context) (int, error) {
		return 0, errs.Unexpected(errors.New("disk on fire"))
	})
	for _, path := range []string{"/api/projects", "/healthz"} {
		r := a.do("GET", path, "")
		if r.status != 500 || r.field("error.code") != "internal" || strings.Contains(r.raw, "disk on fire") {
			t.Errorf("%s: %d %s", path, r.status, r.raw)
		}
	}
	if !strings.Contains(a.log.String(), "disk on fire") {
		t.Errorf("cause not logged:\n%s", a.log.String())
	}
}

// brokenService fails listing projects with an unexpected error.
type brokenService struct{ store.Service }

func (brokenService) ListProjects(context.Context, query.View) (query.Page[store.Project], error) {
	return query.Page[store.Project]{}, errs.Unexpected(errors.New("disk on fire"))
}

func TestHealthAndRequestLog(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	want, err := a.st.SchemaVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r := a.do("GET", "/healthz", "")
	if r.status != 200 || r.field("ok") != true || r.field("schema_version").(float64) != float64(want) {
		t.Errorf("health = %d %s", r.status, r.raw)
	}
	a.do("POST", "/api/projects", `{"name":"Launch"}`)
	a.log.Reset()
	a.do("GET", "/api/projects/named/Launch", "")
	if strings.Contains(a.log.String(), "Launch") {
		t.Errorf("the log holds the name:\n%s", a.log)
	}
	if got := a.requests(); len(got) != 1 || got[0]["route"] != "GET /api/projects/named/{name}" || got[0]["status"].(float64) != 200 {
		t.Errorf("request entries = %v", got)
	}

	t.Run("logged page", func(t *testing.T) {
		a.log.Reset()
		a.serve("GET", "/today", "")
		if got := a.requests(); len(got) != 1 || got[0]["route"] != "GET /today" || got[0]["status"].(float64) != 200 {
			t.Errorf("request entries = %v", got)
		}
	})

	t.Run("logged miss", func(t *testing.T) {
		a.log.Reset()
		a.serve("GET", "/api/nowhere", "")
		a.serve("GET", "/nowhere", "")
		got := a.requests()
		if len(got) != 2 {
			t.Fatalf("request entries = %v", got)
		}
		for _, e := range got {
			if e["route"] != "unmatched" || e["status"].(float64) != 404 {
				t.Errorf("request entries = %v", got)
			}
		}
	})
}

// requests reads the request entries from the log.
func (a *api) requests() []map[string]any {
	a.t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(a.log.String()), "\n") {
		var e map[string]any
		if err := jsonv2.Unmarshal([]byte(line), &e); err != nil {
			a.t.Fatal(err)
		}
		if e["msg"] == "request" {
			out = append(out, e)
		}
	}
	return out
}
