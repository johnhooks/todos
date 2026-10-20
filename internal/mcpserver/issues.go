package mcpserver

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/query"
	"todos/internal/store"
)

var getTodoTool = &mcp.Tool{
	Name: "get_todo",
	Description: "Read one issue on the todo list by its id, with everything connected to it: its parent, sub-issues, " +
		"links (pull requests, tickets, threads and files, with their last known state), comments, and relations " +
		"to other issues (blocks, blocked_by, related, duplicate_of).",
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {"id": {"type": "integer", "minimum": 1, "description": "The issue's id."}},
		"required": ["id"],
		"additionalProperties": false
	}`),
	Annotations: readOnly,
}

func (t tools) getTodo(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID *int64 `json:"id"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := issueID(in.ID)
	if err != nil {
		return nil, err
	}
	d, err := t.svc.GetIssue(ctx, id)
	if err != nil {
		return nil, err
	}
	return encoded(httpapi.EncodeIssue(d))
}

// viewField is a field a view can filter issues on, as the store defines it,
// with the operators it takes and what list_todos's description says of it.
type viewField struct {
	name string
	ops  []query.Operator
	note string
}

var (
	idOps   = []query.Operator{query.OpIs, query.OpIsNot, query.OpIsAny, query.OpIsNone}
	dateOps = []query.Operator{query.OpIs, query.OpIsNot, query.OpBefore, query.OpAfter, query.OpBeforeInc, query.OpAfterInc, query.OpOn}
)

var issueFields = []viewField{
	{"status", idOps, "one of " + either(store.Statuses())},
	{"priority", idOps, "one of " + either(store.Priorities())},
	{"project_id", idOps, "a project's id; null for no project"},
	{"parent_id", idOps, "the parent issue's id; null for a top-level issue"},
	{"labels", []query.Operator{query.OpIsAny, query.OpIsAll, query.OpIsNone}, "label names"},
	{"person", []query.Operator{query.OpIs}, "who the issue waits on or is owed to"},
	{"link", []query.Operator{query.OpIs}, "a link's URL or ref, such as acme/repo#12 or ABC-123"},
	{"due_on", dateOps, "a date; is and isNot take only null, for no due date or any"},
	{"created_at", dateOps, "a date or time; is and isNot take only null"},
	{"updated_at", dateOps, "a date or time; is and isNot take only null"},
	{"closed_at", dateOps, "a date or time; is and isNot take only null, for open or closed"},
	{"snoozed", []query.Operator{query.OpIs, query.OpIsAny}, "true or false"},
	{"blocked", []query.Operator{query.OpIs}, "true for an issue an open issue blocks"},
	{"deleted", []query.Operator{query.OpIs}, "true lists deleted issues only"},
}

var issueSorts = []string{"priority", "due_on", "created_at", "updated_at", "closed_at", "title", "id"}

func either[T ~string](xs []T) string {
	words := make([]string, len(xs))
	for i, x := range xs {
		words[i] = string(x)
	}
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

var listTodosTool = &mcp.Tool{
	Name:        "list_todos",
	Description: listDescription(),
	InputSchema: listSchema(),
	Annotations: readOnly,
}

func listDescription() string {
	var b strings.Builder
	b.WriteString(`List issues on the owner's todo list. With no view it returns the open and waiting issues that are neither snoozed nor deleted, most urgent first, every match on one page. A view narrows, searches, sorts and pages the list:
- search: text found in titles and notes.
- filters: a list of {field, operator, value}, all applied together. A filter on status, snoozed or deleted replaces that default.
- sort: {field, direction}, direction asc or desc, by ` + strings.Join(issueSorts, ", ") + `.
- page, from 1, and perPage. Without perPage every match comes back; set it when the list may be long.
Operators: is and isNot take one value, or null for an empty field; isAny, isNone and isAll take a list; before, after, beforeInc and afterInc take a date (YYYY-MM-DD) or an RFC 3339 time; on takes a date.
Fields:
`)
	for _, f := range issueFields {
		ops := make([]string, len(f.ops))
		for i, op := range f.ops {
			ops[i] = string(op)
		}
		fmt.Fprintf(&b, "- %s (%s): %s.\n", f.name, strings.Join(ops, ", "), f.note)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func listSchema() json.RawMessage {
	var fields []string
	ops := map[query.Operator]bool{}
	var opNames []string
	for _, f := range issueFields {
		fields = append(fields, f.name)
		for _, op := range f.ops {
			if !ops[op] {
				ops[op] = true
				opNames = append(opNames, string(op))
			}
		}
	}
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"view": map[string]any{
				"type":        "object",
				"description": "Which issues to list, in what order and which page; see the tool's description.",
				"properties": map[string]any{
					"search": map[string]any{"type": "string"},
					"filters": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"field":    map[string]any{"type": "string", "enum": fields},
								"operator": map[string]any{"type": "string", "enum": opNames},
								"value":    map[string]any{},
							},
							"required":             []string{"field", "operator", "value"},
							"additionalProperties": false,
						},
					},
					"sort": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"field":     map[string]any{"type": "string", "enum": issueSorts},
							"direction": map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
						},
						"required":             []string{"field"},
						"additionalProperties": false,
					},
					"page":    map[string]any{"type": "integer", "minimum": 0},
					"perPage": map[string]any{"type": "integer", "minimum": 0},
				},
				"additionalProperties": false,
			},
		},
		"additionalProperties": false,
	}
	data, err := json.Marshal(schema)
	if err != nil {
		panic(err)
	}
	return data
}

func (t tools) listTodos(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		View jsontext.Value `json:"view"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	var v query.View
	if in.View != nil {
		// ParseView reads null as an empty view, so anything but an object
		// is refused here.
		if in.View.Kind() != '{' {
			return nil, errs.Field("view", "view must be a JSON object.")
		}
		var err error
		if v, err = query.ParseView(in.View); err != nil {
			return nil, err
		}
	}
	p, err := t.svc.ListIssues(ctx, v)
	if err != nil {
		return nil, err
	}
	return encoded(httpapi.EncodeIssues(p))
}
