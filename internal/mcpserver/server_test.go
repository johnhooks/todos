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

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// env is the MCP endpoint mounted on the API server, as todos serve mounts
// it, over a fresh store in a temporary file, with its log kept.
type env struct {
	t    *testing.T
	path string
	st   *store.Store
	api  *httpapi.Server
	log  *bytes.Buffer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todos.db")
	st, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e := &env{t: t, path: path, st: st, log: &bytes.Buffer{}}
	e.mount(st)
	return e
}

func (e *env) mount(svc Service) {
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
	if !r.isError {
		conforms(e.t, tool, args)
	}
	return r
}

var toolsByName = map[string]*mcp.Tool{}

func init() {
	for _, t := range []*mcp.Tool{listTodosTool, getTodoTool, addTodoTool, updateTodoTool, addCommentTool, updateCommentTool, addLinkTool, removeLinkTool, listLabelsTool, addLabelTool, removeLabelTool, listPeopleTool, addPersonTool, updatePersonTool} {
		toolsByName[t.Name] = t
	}
}

// conforms checks that arguments a tool accepted also satisfy the input
// schema it advertises, so a client that checks the schema before calling is
// never kept from what the tool takes.
func conforms(t *testing.T, tool, args string) {
	t.Helper()
	data, err := jsonv2.Marshal(toolsByName[tool].InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var schema jsonschema.Schema
	if err := jsonv2.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		t.Fatalf("%s schema: %v", tool, err)
	}
	instance := map[string]any{}
	if args != "" {
		if err := jsonv2.Unmarshal([]byte(args), &instance); err != nil {
			t.Fatal(err)
		}
	}
	if err := resolved.Validate(instance); err != nil {
		t.Errorf("%s accepted %s, which its schema refuses: %v", tool, args, err)
	}
}

// refused checks that r is a tool error with code and field.
func refused(t *testing.T, r result, code errs.Code, field string) {
	t.Helper()
	if !r.isError || r.get("error.code") != string(code) || (field != "" && r.get("error.field") != field) {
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
		want := []string{"add_comment", "add_label", "add_link", "add_person", "add_todo", "get_todo", "list_labels", "list_people", "list_todos", "remove_label", "remove_link", "update_comment", "update_person", "update_todo"}
		if !slices.Equal(names, want) {
			t.Errorf("tools = %v", names)
		}
		if header.Get("Mcp-Session-Id") != "" || listHeader.Get("Mcp-Session-Id") != "" {
			t.Error("the server issued a session id")
		}
	})

	t.Run("Someday advertised", func(t *testing.T) {
		res, _ := e.rpc("tools/list", `{}`)
		for _, item := range res["tools"].([]any) {
			tool := item.(map[string]any)
			if tool["name"] != "add_todo" && tool["name"] != "update_todo" {
				continue
			}
			schema := tool["inputSchema"].(map[string]any)
			status := schema["properties"].(map[string]any)["status"].(map[string]any)
			values := status["enum"].([]any)
			if !slices.Contains(values, any("someday")) || !strings.Contains(status["description"].(string), "someday") {
				t.Errorf("%s status: %v", tool["name"], status)
			}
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
			name := tool["name"].(string)
			readOnly := slices.Contains([]string{"list_todos", "get_todo", "list_labels", "list_people"}, name)
			destructive := slices.Contains([]string{"update_todo", "update_comment", "remove_link", "remove_label", "update_person"}, name)
			ok := a["readOnlyHint"] == readOnly && a["openWorldHint"] == false
			if !readOnly {
				ok = ok && a["destructiveHint"] == destructive
			}
			if !ok {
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

	t.Run("Comment rule sent", func(t *testing.T) {
		res, _ := e.initialize()
		text, _ := res["instructions"].(string)
		for _, word := range []string{"add_comment", "update_comment", "comment on update_todo", "not in notes", "history true"} {
			if !strings.Contains(text, word) {
				t.Errorf("the instructions do not name %s", word)
			}
		}
	})

	t.Run("people rule sent", func(t *testing.T) {
		res, _ := e.initialize()
		text, _ := res["instructions"].(string)
		for _, word := range []string{"list_people", "add_person", "update_person", "person_stale"} {
			if !strings.Contains(text, word) {
				t.Errorf("the instructions do not name %s", word)
			}
		}
	})

	t.Run("Pick rule sent", func(t *testing.T) {
		res, _ := e.initialize()
		text, _ := res["instructions"].(string)
		// The rule is one sentence, naming both ways of putting an item in Today.
		var rule string
		for sentence := range strings.SplitSeq(text, ". ") {
			if strings.Contains(sentence, "only when the owner asks") {
				rule = sentence
			}
		}
		for _, word := range []string{"today", "doing"} {
			if !strings.Contains(rule, word) {
				t.Errorf("the pick rule %q does not name %s", rule, word)
			}
		}
	})

	t.Run("capture rule sent", func(t *testing.T) {
		res, _ := e.initialize()
		text, _ := res["instructions"].(string)
		for _, word := range []string{"add_todo", "source", "if_revision", "issue_stale", "Someday holds uncommitted possibilities; set work aside only when the owner asks"} {
			if !strings.Contains(text, word) {
				t.Errorf("the instructions do not name %s", word)
			}
		}
		if !strings.Contains(text, "re-evaluate") || !strings.Contains(text, "never blindly retry") {
			t.Error("missing conflict recovery guidance")
		}
		// They reach every session, so they stay short.
		if len(text) >= 2048 {
			t.Errorf("instructions are %d bytes, want under 2 KB", len(text))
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
		{"view as a string", "list_todos", `{"view":"{\"per_page\":1}"}`, "view"},
		{"view as null", "list_todos", `{"view":null}`, "view"},
		{"null argument", "add_todo", `{"title":"Reply on ABC-123","notes":null}`, "notes"},
		{"arguments that are not an object", "list_todos", `[]`, "arguments"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			refused(t, e.call(tt.tool, tt.args), errs.Invalid, tt.field)
		})
	}
}

func TestInternalFailure(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.mount(brokenIssues{e.st})
	r := e.call("list_todos", "")
	refused(t, r, errs.Internal, "")
	if strings.Contains(r.text, "disk on fire") {
		t.Errorf("the cause reached the agent: %s", r.text)
	}
	if !strings.Contains(e.log.String(), "disk on fire") || !strings.Contains(e.log.String(), `"tool":"list_todos"`) {
		t.Errorf("cause not logged with the tool:\n%s", e.log)
	}
}

// brokenIssues fails listing issues with an unexpected error.
type brokenIssues struct{ Service }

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

func TestWriteScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t)

	t.Run("chained writes", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		linked := e.call("add_link", `{"id":`+itoa(id)+`,"url":"https://github.com/acme/repo/pull/12"}`)
		at, _ := linked.get("revision").(float64)
		if r := e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(int64(at))+`,"status":"done"}`); r.isError || r.get("status") != "done" {
			t.Errorf("answered %s", r.text)
		}
	})

	t.Run("entry point recorded", func(t *testing.T) {
		added := e.call("add_todo", `{"title":"Ship the release"}`)
		id := int64(added.get("id").(float64))
		e.call("add_link", `{"id":`+itoa(id)+`,"url":"https://github.com/acme/repo/pull/12"}`)
		removed := e.call("remove_link", `{"id":`+itoa(id)+`,"link":"acme/repo#12"}`)
		at, _ := removed.get("revision").(float64)
		if r := e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(int64(at))+`,"priority":"high","reason":"shipped"}`); r.isError {
			t.Fatalf("answered %s", r.text)
		}
		p, err := e.st.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", id)}})
		if err != nil {
			t.Fatal(err)
		}
		reasons := map[string]string{}
		for _, cs := range p.Items {
			if cs.Via != "mcp" {
				t.Errorf("%s recorded entry point %q", cs.Op, cs.Via)
			}
			reasons[cs.Op] = cs.Reason
		}
		if len(reasons) != 4 || reasons["update_issue"] != "shipped" {
			t.Errorf("changesets = %v", reasons)
		}
	})

	t.Run("reason that is not one line", func(t *testing.T) {
		id := e.add(store.NewIssue{Title: "Reply on ABC-123"})
		at := e.call("get_todo", `{"id":`+itoa(id)+`}`).get("revision").(float64)
		r := e.call("update_todo", `{"id":`+itoa(id)+`,"if_revision":`+itoa(int64(at))+`,"status":"done","reason":"one\ntwo"}`)
		refused(t, r, errs.Invalid, "reason")
		if is, _ := e.st.GetIssue(ctx, id); is.Status != store.StatusOpen {
			t.Errorf("status = %s, want it unchanged", is.Status)
		}
	})
}

// Invalid or legacy precondition: runtime decoding must enforce the schemas too.
func TestRevisionArguments(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	id := e.add(store.NewIssue{Title: "issue"})
	person := e.person(store.NewPerson{Name: "Sam Lee"})
	for _, tool := range []struct {
		name string
		id   int64
	}{{"update_todo", id}, {"update_person", person}} {
		for _, value := range []string{`"1"`, `null`, `true`, `1.5`, `0`, `-1`, `9007199254740992`, `9223372036854775808`} {
			refused(t, e.call(tool.name, `{"id":`+itoa(tool.id)+`,"if_revision":`+value+`}`), errs.Invalid, "if_revision")
		}
		for _, body := range []string{`"if_updated_at":"2026-10-14T09:00:00Z"`, `"if_revision":1,"if_updated_at":"2026-10-14T09:00:00Z"`} {
			refused(t, e.call(tool.name, `{"id":`+itoa(tool.id)+`,`+body+`}`), errs.Invalid, "if_updated_at")
		}
	}
	t.Run("name-only revision optional", func(t *testing.T) {
		r := e.call("update_person", `{"id":`+itoa(person)+`,"name":"Samuel Lee"}`)
		if r.isError {
			t.Fatal(r.text)
		}
		refused(t, e.call("update_person", `{"id":`+itoa(person)+`,"name":"Sam","if_revision":1}`), errs.PersonStale, "if_revision")
	})
	for _, tool := range []*mcp.Tool{updateTodoTool, updatePersonTool} {
		var schema map[string]any
		raw, err := jsonv2.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		if err := jsonv2.Unmarshal(raw, &schema); err != nil {
			t.Fatal(err)
		}
		props := schema["properties"].(map[string]any)
		p := props["if_revision"].(map[string]any)
		if p["type"] != "integer" || p["minimum"] != float64(1) || p["maximum"] != float64(store.MaxRevision) {
			t.Fatalf("revision schema: %v", p)
		}
		if _, ok := props["if_updated_at"]; ok {
			t.Fatal("legacy precondition advertised")
		}
	}
}
