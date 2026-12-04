package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
	"todos/internal/store"
)

var sourceProp = map[string]any{"type": "string", "description": "The session's repository or directory, recorded as where the write came from."}

var addCommentTool = &mcp.Tool{
	Name: "add_comment",
	Description: "Add a comment to an issue: something that happened, such as a pull request merging or a ticket being " +
		"reassigned, with its date and source link. It leaves the issue's notes and fields alone and needs no if_revision. " +
		"To explain a change to the issue, give the comment to update_todo instead. " +
		"Answers with the issue as get_todo reads it, with its new revision.",
	InputSchema: objectSchema(map[string]any{
		"id":     map[string]any{"type": "integer", "minimum": 1, "description": "The issue's id."},
		"body":   map[string]any{"type": "string", "description": "The comment, in markdown."},
		"source": sourceProp,
		"reason": reasonProp,
	}, "id", "body"),
	Annotations: adds,
}

func (t tools) addComment(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID     *int64  `json:"id"`
		Body   *string `json:"body"`
		Source *string `json:"source"`
		Reason *string `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := recordID(in.ID)
	if err != nil {
		return nil, err
	}
	if in.Body == nil {
		return nil, errs.Field("body", "body is required.")
	}
	ctx = writing(ctx, in.Reason)
	if ctx, err = sourced(ctx, in.Source); err != nil {
		return nil, err
	}
	if _, err := t.svc.AddComment(ctx, id, *in.Body); err != nil {
		return nil, err
	}
	return t.issue(ctx, id)
}

var updateCommentTool = &mcp.Tool{
	Name: "update_comment",
	Description: "Replace a comment's text, only to correct it or when the owner asks; never rewrite what the owner " +
		"wrote otherwise. History keeps the old text. if_revision is the revision of the comment's issue as last read; " +
		"if the issue has changed since, the edit is refused as issue_stale: reread and re-evaluate before retrying. " +
		"Answers with the comment's issue as get_todo reads it.",
	InputSchema: objectSchema(map[string]any{
		"id":   map[string]any{"type": "integer", "minimum": 1, "description": "The comment's id."},
		"body": map[string]any{"type": "string", "description": "The comment's new text, in markdown."},
		"if_revision": map[string]any{"type": "integer", "minimum": 1, "maximum": store.MaxRevision,
			"description": "The revision of the comment's issue as last read."},
		"source": sourceProp,
		"reason": reasonProp,
	}, "id", "body", "if_revision"),
	Annotations: destructive,
}

func (t tools) updateComment(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID         *int64  `json:"id"`
		Body       *string `json:"body"`
		IfRevision *int64  `json:"if_revision"`
		Source     *string `json:"source"`
		Reason     *string `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := recordID(in.ID)
	if err != nil {
		return nil, err
	}
	if in.Body == nil {
		return nil, errs.Field("body", "body is required.")
	}
	seen, err := readRevision(in.IfRevision, "issue")
	if err != nil {
		return nil, err
	}
	ctx = writing(ctx, in.Reason)
	if ctx, err = sourced(ctx, in.Source); err != nil {
		return nil, err
	}
	c, err := t.svc.EditComment(ctx, id, store.CommentPatch{Body: *in.Body, IfRevision: &seen})
	if err != nil {
		return nil, err
	}
	return t.issue(ctx, c.IssueID)
}
