package mcpserver

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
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
		"to other issues (blocks, blocked_by, related, duplicate_of). With history true it adds the issue's trail: every " +
		"write to it, oldest first, with who made it, why, the fields it changed and its comment.",
	InputSchema: json.RawMessage(`{
		"type": "object",
		"properties": {
			"id": {"type": "integer", "minimum": 1, "description": "The issue's id."},
			"history": {"type": "boolean", "description": "true adds the issue's trail as history."}
		},
		"required": ["id"],
		"additionalProperties": false
	}`),
	Annotations: readOnly,
}

func (t tools) getTodo(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID      *int64 `json:"id"`
		History bool   `json:"history"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := recordID(in.ID)
	if err != nil {
		return nil, err
	}
	if !in.History {
		return t.issue(ctx, id)
	}
	d, err := t.svc.GetIssue(ctx, id)
	if err != nil {
		return nil, err
	}
	body, err := encoded(httpapi.EncodeIssue(d))
	if err != nil {
		return nil, err
	}
	return t.withHistory(ctx, d, body)
}

// issue answers with an issue as get_todo reads it. Every write answers with
// it too, so the agent holds the issue's links and its new revision, which a
// link write moves as an update does.
func (t tools) issue(ctx context.Context, id int64) ([]byte, error) {
	d, err := t.svc.GetIssue(ctx, id)
	if err != nil {
		return nil, err
	}
	return encoded(httpapi.EncodeIssue(d))
}

// issueProps are the arguments add_todo and update_todo share.
func issueProps() map[string]any {
	return map[string]any{
		"title":    map[string]any{"type": "string", "description": "One line that says what to do."},
		"notes":    map[string]any{"type": "string", "description": "Detail the title leaves out: what the item is, written once. Never append updates; record what happens as a comment."},
		"status":   map[string]any{"type": "string", "enum": store.Statuses(), "description": "doing picks it for today; waiting needs waiting_on; someday sets it aside as a possibility; done and dropped close the issue."},
		"priority": map[string]any{"type": "string", "enum": store.Priorities()},
		"waiting_on": map[string]any{"type": "array", "items": personID,
			"description": "The ids of the people the next move belongs to, from list_people; only on a waiting issue."},
		"owed_to": map[string]any{"type": "array", "items": personID,
			"description": "The ids of the people the outcome is owed to, from list_people."},
		"due_on":        map[string]any{"type": "string", "format": "date", "description": "When it is due, YYYY-MM-DD."},
		"snoozed_until": map[string]any{"type": "string", "format": "date", "description": "Out of the default list until this date, YYYY-MM-DD."},
		"today":         map[string]any{"type": "boolean", "description": "true picks it for today and false takes it out, which a doing issue refuses; only when the owner asks."},
		"parent_id":     map[string]any{"type": "integer", "minimum": 1, "description": "The parent issue's id, making this a sub-issue."},
		"project":       map[string]any{"type": "string", "description": "An existing project's name; no project is ever created here."},
		"reason":        reasonProp,
	}
}

var personID = map[string]any{"type": "integer", "minimum": 1}

var reasonProp = map[string]any{"type": "string", "description": "Why, in one line; kept in the issue's history."}

var addTodoTool = &mcp.Tool{
	Name: "add_todo",
	Description: "Add an issue to the owner's todo list, with its links, in one write. Look for an existing item by " +
		"its link first, with list_todos filtering on link, status is_any [open, doing, waiting, someday, done, dropped] and snoozed is_any [true, false]. Without project, a " +
		"sub-issue takes its parent's. labels puts labels on it in the same write. " + labelRules + " " +
		"Answers with the issue as get_todo reads it.",
	InputSchema: addSchema(),
	Annotations: adds,
}

func addSchema() json.RawMessage {
	props := issueProps()
	props["status"].(map[string]any)["description"] = "open, or waiting when waiting_on is given; doing picks it for today; someday is an uncommitted possibility; done and dropped close the issue."
	props["source"] = map[string]any{"type": "string", "description": "Where it was captured: the session's repository or directory."}
	props["links"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"},
		"description": "URLs or absolute paths it came from: pull requests, tickets, threads, files."}
	props["labels"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"},
		"description": "Label names to put on it; created on first use, so call list_labels first."}
	return objectSchema(props, "title")
}

func (t tools) addTodo(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		Title        string         `json:"title"`
		Notes        string         `json:"notes"`
		Status       store.Status   `json:"status"`
		Priority     store.Priority `json:"priority"`
		WaitingOn    []int64        `json:"waiting_on"`
		OwedTo       []int64        `json:"owed_to"`
		DueOn        string         `json:"due_on"`
		SnoozedUntil string         `json:"snoozed_until"`
		Today        bool           `json:"today"`
		Source       string         `json:"source"`
		ParentID     int64          `json:"parent_id"`
		Project      *string        `json:"project"`
		Links        []string       `json:"links"`
		Labels       []string       `json:"labels"`
		Reason       *string        `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	ctx = writing(ctx, in.Reason)
	ctx, err := sourced(ctx, &in.Source)
	if err != nil {
		return nil, err
	}
	is := store.NewIssue{
		Title: in.Title, Notes: in.Notes, Status: in.Status, Priority: in.Priority,
		WaitingOn: in.WaitingOn, OwedTo: in.OwedTo, DueOn: in.DueOn, SnoozedUntil: in.SnoozedUntil,
		Today: in.Today, Source: in.Source, ParentID: in.ParentID, Links: in.Links, Labels: in.Labels,
	}
	if in.Project != nil {
		id, err := t.projectID(ctx, *in.Project)
		if err != nil {
			return nil, err
		}
		is.ProjectID = &id
	}
	added, err := t.svc.AddIssue(ctx, is)
	if err != nil {
		return nil, err
	}
	return t.issue(ctx, added.ID)
}

// cleared are the fields update_todo clears with null. waiting_on takes null
// too, but only a status other than waiting clears it: a waiting issue must
// name who it waits on.
var cleared = []string{"notes", "priority", "owed_to", "due_on", "snoozed_until", "parent_id", "project"}

var updateTodoTool = &mcp.Tool{
	Name: "update_todo",
	Description: "Change an issue on the todo list. Give only the fields to change; null clears " + either(cleared) +
		", and a status other than waiting clears waiting_on. waiting_on and owed_to replace the whole list; an " +
		"empty list clears either, as null does. " +
		"add_labels and remove_labels add and remove labels without touching the issue's others, in the same write and " +
		"under the same if_revision; a bad name changes nothing, and a name in both lists is refused. " + labelRules + " " +
		"if_revision is the issue's revision as last read, from get_todo, list_todos or a write's answer; " +
		"if the issue has changed since, the update is refused as issue_stale: reread and re-evaluate the edit before retrying. " +
		"comment adds a comment in the same write, explaining the change; give the one-line why as reason and the detail as comment. " +
		"Close an issue, done or dropped, only when the owner says so. Answers with the issue as get_todo reads it.",
	InputSchema: updateSchema(),
	Annotations: destructive,
}

func updateSchema() json.RawMessage {
	props := issueProps()
	for _, key := range append(cleared, "waiting_on") {
		p := props[key].(map[string]any)
		p["type"] = []any{p["type"], "null"}
		if enum, ok := p["enum"].([]store.Priority); ok {
			// enum is checked apart from type, so null must be in it too.
			values := []any{nil}
			for _, v := range enum {
				values = append(values, v)
			}
			p["enum"] = values
		}
	}
	props["id"] = map[string]any{"type": "integer", "minimum": 1, "description": "The issue's id."}
	props["if_revision"] = map[string]any{"type": "integer", "minimum": 1, "maximum": store.MaxRevision,
		"description": "The issue's revision as last read."}
	props["comment"] = map[string]any{"type": "string", "description": "A comment, in markdown, added with the change and attached to it."}
	props["add_labels"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"},
		"description": "Label names to put on the issue; created on first use, so call list_labels first."}
	props["remove_labels"] = map[string]any{"type": "array", "items": map[string]any{"type": "string"},
		"description": "Label names to take off the issue; an unknown label is refused."}
	props["source"] = sourceProp
	return objectSchema(props, "id", "if_revision")
}

func (t tools) updateTodo(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID           *int64                   `json:"id"`
		IfRevision   *int64                   `json:"if_revision"`
		Title        *string                  `json:"title"`
		Status       *store.Status            `json:"status"`
		Notes        optional[string]         `json:"notes"`
		Priority     optional[store.Priority] `json:"priority"`
		WaitingOn    optional[[]int64]        `json:"waiting_on"`
		OwedTo       optional[[]int64]        `json:"owed_to"`
		DueOn        optional[string]         `json:"due_on"`
		SnoozedUntil optional[string]         `json:"snoozed_until"`
		Today        *bool                    `json:"today"`
		ParentID     optional[int64]          `json:"parent_id"`
		Project      optional[string]         `json:"project"`
		Comment      *string                  `json:"comment"`
		AddLabels    []string                 `json:"add_labels"`
		RemoveLabels []string                 `json:"remove_labels"`
		Source       *string                  `json:"source"`
		Reason       *string                  `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := recordID(in.ID)
	if err != nil {
		return nil, err
	}
	seen, err := readRevision(in.IfRevision, "issue")
	if err != nil {
		return nil, err
	}
	ctx = writing(ctx, in.Reason)
	if ctx, err = sourced(ctx, in.Source); err != nil {
		return nil, err
	}
	p := store.IssuePatch{
		Title: in.Title, Status: in.Status, Notes: in.Notes.orClear(""), Priority: in.Priority.orClear(store.PriorityNone),
		WaitingOn: in.WaitingOn.orClear([]int64{}), OwedTo: in.OwedTo.orClear([]int64{}),
		DueOn: in.DueOn.orClear(""), SnoozedUntil: in.SnoozedUntil.orClear(""), Today: in.Today,
		ParentID: in.ParentID.orClear(0), IfRevision: &seen, Comment: in.Comment,
		AddLabels: in.AddLabels, RemoveLabels: in.RemoveLabels,
	}
	if in.Project.Set {
		var projectID int64
		if !in.Project.Null {
			if projectID, err = t.projectID(ctx, in.Project.Value); err != nil {
				return nil, err
			}
		}
		p.ProjectID = &projectID
	}
	if _, err := t.svc.UpdateIssue(ctx, id, p); err != nil {
		return nil, err
	}
	return t.issue(ctx, id)
}

// projectID finds a project by name: an agent knows a project's name from the
// conversation, not its id.
func (t tools) projectID(ctx context.Context, name string) (int64, error) {
	p, err := t.svc.ProjectByName(ctx, name)
	if errors.Is(err, errs.ProjectNotFound) {
		_, msg := errs.Public(err)
		return 0, errs.NewField(errs.ProjectNotFound, "project", msg)
	}
	if err != nil {
		return 0, err
	}
	// ProjectByName finds deleted projects too; the store would refuse one
	// by an id the agent never gave.
	if !p.DeletedAt.IsZero() {
		return 0, errs.NewField(errs.ProjectDeleted, "project", fmt.Sprintf("Project %q is deleted; restore it first.", p.Name))
	}
	return p.ID, nil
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
	{"person", []query.Operator{query.OpIs}, "a person's id, from list_people, matching issues that wait on them or are owed to them"},
	{"link", []query.Operator{query.OpIs}, "a link's URL or ref, such as acme/repo#12 or ABC-123"},
	{"due_on", dateOps, "a date; is and is_not take only null, for no due date or any"},
	{"created_at", dateOps, "a date or time; is and is_not take only null"},
	{"updated_at", dateOps, "a date or time; is and is_not take only null"},
	{"closed_at", dateOps, "a date or time; is and is_not take only null, for open or closed"},
	{"snoozed", []query.Operator{query.OpIs, query.OpIsAny}, "true or false"},
	{"today", []query.Operator{query.OpIs}, "true for issues picked for today"},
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
	InputSchema: viewSchema(issueFields, issueSorts, "Which issues to list, in what order and which page; see the tool's description."),
	Annotations: readOnly,
}

func listDescription() string {
	var b strings.Builder
	fmt.Fprintf(&b, `List issues on the owner's todo list. With no view it returns the open, doing and waiting issues that are neither snoozed nor deleted, most urgent first, %[1]d to a page. A view narrows, searches, sorts and pages the list:
- search: text found in titles and notes.
- filters: a list of {field, operator, value}, all applied together. A filter on status, snoozed or deleted replaces that default.
- sort: {field, direction}, direction asc or desc, by `+strings.Join(issueSorts, ", ")+`.
- page, from 1, and per_page: %[1]d unless given, -1 for every match. total and total_pages say how many there are.
Operators: is and is_not take one value, or null for an empty field; is_any, is_none and is_all take a list; before, after, before_inc and after_inc take a date (YYYY-MM-DD) or an RFC 3339 time; on takes a date.
Fields:
`, query.DefaultPerPage)
	return b.String() + fieldLines(issueFields)
}

// fieldLines names each field a view can filter on, with its operators and
// what it takes, one to a line.
func fieldLines(fields []viewField) string {
	var b strings.Builder
	for _, f := range fields {
		ops := make([]string, len(f.ops))
		for i, op := range f.ops {
			ops[i] = string(op)
		}
		fmt.Fprintf(&b, "- %s (%s): %s.\n", f.name, strings.Join(ops, ", "), f.note)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// viewSchema is a list tool's input schema: an optional view filtering on
// fields and sorted by sorts. about describes the view.
func viewSchema(viewFields []viewField, sorts []string, about string) json.RawMessage {
	var fields []string
	ops := map[query.Operator]bool{}
	var opNames []string
	for _, f := range viewFields {
		fields = append(fields, f.name)
		for _, op := range f.ops {
			if !ops[op] {
				ops[op] = true
				opNames = append(opNames, string(op))
			}
		}
	}
	return objectSchema(map[string]any{
		"view": map[string]any{
			"type":        "object",
			"description": about,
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
						"field":     map[string]any{"type": "string", "enum": sorts},
						"direction": map[string]any{"type": "string", "enum": []string{"asc", "desc"}},
					},
					"required":             []string{"field"},
					"additionalProperties": false,
				},
				"page":     map[string]any{"type": "integer", "minimum": 0},
				"per_page": map[string]any{"type": "integer", "minimum": query.EveryMatch, "not": map[string]any{"const": 0}},
			},
			"additionalProperties": false,
		},
	})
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
		// ParseView's own refusal of a view that is not an object names the
		// view as a key inside itself.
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
