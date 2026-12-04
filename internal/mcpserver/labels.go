package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
	"todos/internal/httpapi"
)

// labelRules is what a session needs to know about labels, which it sees only
// through these descriptions.
const labelRules = "A label is created the first time it is added, so a misspelled name makes a new label: call list_labels " +
	"first and reuse an existing one. Names equal ignoring case, in any script, are one label (É and é, but not é and e), and the first spelling is kept. " +
	"A name is one line of text with no control characters and no length limit."

var listLabelsTool = &mcp.Tool{
	Name: "list_labels",
	Description: "List every label with open_issues, the number of open, doing and waiting issues carrying it, ordered by name. " +
		"Call it before adding a label, to reuse a name that exists. " + labelRules,
	InputSchema: objectSchema(map[string]any{}),
	Annotations: readOnly,
}

func (t tools) listLabels(ctx context.Context, args []byte) ([]byte, error) {
	var in struct{}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	labels, err := t.svc.ListLabels(ctx)
	if err != nil {
		return nil, err
	}
	body, err := encoded(httpapi.EncodeLabels(labels))
	if err != nil {
		return nil, err
	}
	// Structured content has to be an object; the items are the API's.
	return append(append([]byte(`{"labels":`), body...), '}'), nil
}

var addLabelTool = &mcp.Tool{
	Name: "add_label",
	Description: "Put a label on an issue. Adding a label the issue has changes nothing. " + labelRules +
		" To change an issue's fields and labels together, guarded by if_revision, give add_labels to update_todo. " +
		"Answers with the issue as get_todo reads it.",
	InputSchema: objectSchema(map[string]any{
		"id":     map[string]any{"type": "integer", "minimum": 1, "description": "The issue's id."},
		"label":  map[string]any{"type": "string", "description": "The label's name."},
		"reason": reasonProp,
	}, "id", "label"),
	Annotations: adds,
}

func (t tools) addLabel(ctx context.Context, args []byte) ([]byte, error) {
	id, name, reason, err := labelArgs(args)
	if err != nil {
		return nil, err
	}
	if err := t.svc.AddLabel(writing(ctx, reason), id, name); err != nil {
		return nil, labelField(err)
	}
	return t.issue(ctx, id)
}

var removeLabelTool = &mcp.Tool{
	Name: "remove_label",
	Description: "Take a label off an issue; the label itself stays for other issues. A label that exists but is not on the " +
		"issue changes nothing, and one that does not exist is refused as label_not_found. " +
		"Answers with the issue as get_todo reads it.",
	InputSchema: objectSchema(map[string]any{
		"id":     map[string]any{"type": "integer", "minimum": 1, "description": "The issue's id."},
		"label":  map[string]any{"type": "string", "description": "The label's name."},
		"reason": reasonProp,
	}, "id", "label"),
	Annotations: destructive,
}

func (t tools) removeLabel(ctx context.Context, args []byte) ([]byte, error) {
	id, name, reason, err := labelArgs(args)
	if err != nil {
		return nil, err
	}
	if err := t.svc.RemoveLabel(writing(ctx, reason), id, name); err != nil {
		return nil, labelField(err)
	}
	return t.issue(ctx, id)
}

func labelArgs(args []byte) (id int64, name string, reason *string, err error) {
	var in struct {
		ID     *int64  `json:"id"`
		Label  *string `json:"label"`
		Reason *string `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return 0, "", nil, err
	}
	if id, err = recordID(in.ID); err != nil {
		return 0, "", nil, err
	}
	if in.Label == nil {
		return 0, "", nil, errs.Field("label", "label is required.")
	}
	return id, *in.Label, in.Reason, nil
}

// labelField names label where the store's single-label writes name name or
// nothing, since a session knows the argument as label.
func labelField(err error) error {
	var e *errs.Error
	if !errors.As(err, &e) {
		return err
	}
	if e.Field != "name" && (e.Field != "" || e.Code != errs.LabelNotFound) {
		return err
	}
	renamed := *e
	renamed.Field = "label"
	return &renamed
}
