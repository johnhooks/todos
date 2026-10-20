package mcpserver

import (
	"bytes"
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// env is the MCP endpoint mounted on the API server, as todos serve mounts
// it, over a fresh store in a temporary file, with its log kept.
type env struct {
	t   *testing.T
	st  *store.Store
	api *httpapi.Server
	log *bytes.Buffer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{t: t, st: st, log: &bytes.Buffer{}}
	e.mount(st)
	return e
}

func (e *env) mount(svc store.Issues) {
	e.api = httpapi.NewServer(e.st, e.st.SchemaVersion)
	e.api.Mount("/mcp", New(svc, "test"))
}

// serve sends a request through the API server, as a local client would.
func (e *env) serve(method, path, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:8090"
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	ctx := logging.ContextWithLogger(r.Context(), logging.New(e.log, slog.LevelInfo))
	w := httptest.NewRecorder()
	e.api.ServeHTTP(w, r.WithContext(ctx))
	return w
}

// rpc sends one JSON-RPC request to /mcp and returns its result.
func (e *env) rpc(method, params string) (map[string]any, http.Header) {
	e.t.Helper()
	w := e.serve("POST", "/mcp", `{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`)
	var msg struct {
		Result map[string]any `json:"result"`
		Error  any            `json:"error"`
	}
	if err := jsonv2.Unmarshal(w.Body.Bytes(), &msg); err != nil || msg.Error != nil || w.Code != http.StatusOK {
		e.t.Fatalf("%s answered %d: %s", method, w.Code, w.Body)
	}
	return msg.Result, w.Header()
}

func (e *env) initialize() (map[string]any, http.Header) {
	return e.rpc("initialize", `{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"0"}}`)
}

// result is a tool's answer: its structured content, its text and whether
// it is an error.
type result struct {
	structured map[string]any
	text       string
	isError    bool
}

// get reads a nested value, such as "error.field" or "parent.id".
func (r result) get(path string) any {
	var v any = r.structured
	for _, key := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[key]
	}
	return v
}

// call calls a tool with arguments written as JSON, "" for none, and with no
// earlier initialize, which a stateless server does not need.
func (e *env) call(tool, args string) result {
	e.t.Helper()
	params := `{"name":"` + tool + `"}`
	if args != "" {
		params = `{"name":"` + tool + `","arguments":` + args + `}`
	}
	res, _ := e.rpc("tools/call", params)
	r := result{isError: res["isError"] == true}
	r.structured, _ = res["structuredContent"].(map[string]any)
	if content, ok := res["content"].([]any); ok && len(content) == 1 {
		r.text, _ = content[0].(map[string]any)["text"].(string)
	}
	return r
}

// refused checks that r is a tool error with code and field.
func refused(t *testing.T, r result, code, field string) {
	t.Helper()
	if !r.isError || r.get("error.code") != code || (field != "" && r.get("error.field") != field) {
		t.Errorf("answered %s, want a tool error %s naming %q", r.text, code, field)
	}
}

func TestServingScenarios(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	t.Run("tool list", func(t *testing.T) {
		_, header := e.initialize()
		res, listHeader := e.rpc("tools/list", `{}`)
		var names []string
		for _, tool := range res["tools"].([]any) {
			names = append(names, tool.(map[string]any)["name"].(string))
		}
		slices.Sort(names)
		if !slices.Equal(names, []string{"get_todo", "list_todos"}) {
			t.Errorf("tools = %v", names)
		}
		if header.Get("Mcp-Session-Id") != "" || listHeader.Get("Mcp-Session-Id") != "" {
			t.Error("the server issued a session id")
		}
	})

	t.Run("nothing to listen for", func(t *testing.T) {
		res, _ := e.initialize()
		caps, _ := jsonv2.Marshal(res["capabilities"])
		if string(caps) != `{"tools":{}}` {
			t.Errorf("capabilities = %s", caps)
		}
	})

	t.Run("call without a session", func(t *testing.T) {
		is, err := e.st.AddIssue(context.Background(), store.NewIssue{Title: "Reply on ABC-123"})
		if err != nil {
			t.Fatal(err)
		}
		if r := e.call("get_todo", `{"id":`+itoa(is.ID)+`}`); r.isError || r.get("title") != "Reply on ABC-123" {
			t.Errorf("answered %s", r.text)
		}
	})

	t.Run("annotations", func(t *testing.T) {
		res, _ := e.rpc("tools/list", `{}`)
		for _, tool := range res["tools"].([]any) {
			tool := tool.(map[string]any)
			a, _ := tool["annotations"].(map[string]any)
			if a["readOnlyHint"] != true || a["openWorldHint"] != false {
				t.Errorf("%s annotations = %v", tool["name"], a)
			}
		}
	})

	t.Run("instructions sent", func(t *testing.T) {
		res, _ := e.initialize()
		text, _ := res["instructions"].(string)
		if !strings.Contains(text, "list_todos") || !strings.Contains(text, "get_todo") {
			t.Errorf("instructions = %q", text)
		}
	})
}

func TestToolArguments(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	for _, tt := range []struct {
		name, tool, args, field string
	}{
		{"unknown argument", "list_todos", `{"status":"open"}`, "status"},
		{"repeated argument", "get_todo", `{"id":1,"id":2}`, "id"},
		{"argument of the wrong type", "get_todo", `{"id":"4"}`, "id"},
		{"view as a string", "list_todos", `{"view":"{\"perPage\":1}"}`, "view"},
		{"view as null", "list_todos", `{"view":null}`, "view"},
		{"arguments that are not an object", "list_todos", `[]`, "arguments"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			refused(t, e.call(tt.tool, tt.args), errs.CodeInvalid, tt.field)
		})
	}
}

func TestInternalFailure(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.mount(brokenIssues{e.st})
	r := e.call("list_todos", "")
	refused(t, r, errs.CodeInternal, "")
	if strings.Contains(r.text, "disk on fire") {
		t.Errorf("the cause reached the agent: %s", r.text)
	}
	if !strings.Contains(e.log.String(), "disk on fire") || !strings.Contains(e.log.String(), `"tool":"list_todos"`) {
		t.Errorf("cause not logged with the tool:\n%s", e.log)
	}
}

// brokenIssues fails listing issues with an unexpected error.
type brokenIssues struct{ store.Issues }

func (brokenIssues) ListIssues(context.Context, query.View) (query.Page[store.Issue], error) {
	return query.Page[store.Issue]{}, errs.Unexpected(errors.New("disk on fire"))
}

func TestToolLog(t *testing.T) {
	t.Parallel()
	t.Run("logged call", func(t *testing.T) {
		e := newEnv(t)
		if r := e.call("list_todos", `{"view":{"search":"Launch"}}`); r.isError {
			t.Fatalf("answered %s", r.text)
		}
		var entries int
		for line := range strings.Lines(e.log.String()) {
			if strings.Contains(line, `"msg":"tool"`) {
				entries++
				if !strings.Contains(line, `"tool":"list_todos"`) || !strings.Contains(line, `"outcome":"ok"`) {
					t.Errorf("entry = %s", line)
				}
			}
		}
		if entries != 1 || strings.Contains(e.log.String(), "Launch") {
			t.Errorf("want one tool entry and no search text:\n%s", e.log)
		}
	})
}
