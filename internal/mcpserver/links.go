package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
)

var addLinkTool = &mcp.Tool{
	Name: "add_link",
	Description: "Link an issue to the pull request, ticket, thread or file it concerns, by URL or absolute path. " +
		"Answers with the issue as get_todo reads it.",
	InputSchema: objectSchema(map[string]any{
		"id":     map[string]any{"type": "integer", "minimum": 1, "description": "The issue's id."},
		"url":    map[string]any{"type": "string", "description": "A URL or absolute path."},
		"reason": reasonProp,
	}, "id", "url"),
	Annotations: adds,
}

func (t tools) addLink(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID     *int64  `json:"id"`
		URL    *string `json:"url"`
		Reason *string `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := recordID(in.ID)
	if err != nil {
		return nil, err
	}
	if in.URL == nil {
		return nil, errs.Field("url", "url is required.")
	}
	ctx = writing(ctx, in.Reason)
	if _, err := t.svc.AddLink(ctx, id, *in.URL); err != nil {
		return nil, err
	}
	return t.issue(ctx, id)
}

var removeLinkTool = &mcp.Tool{
	Name: "remove_link",
	Description: "Remove a link from an issue, given its URL, path or ref, such as acme/repo#12 or ABC-123. " +
		"Answers with the issue as get_todo reads it.",
	InputSchema: objectSchema(map[string]any{
		"id":     map[string]any{"type": "integer", "minimum": 1, "description": "The issue's id."},
		"link":   map[string]any{"type": "string", "description": "The link's URL, path or ref."},
		"reason": reasonProp,
	}, "id", "link"),
	Annotations: destructive,
}

func (t tools) removeLink(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID     *int64  `json:"id"`
		Link   *string `json:"link"`
		Reason *string `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := recordID(in.ID)
	if err != nil {
		return nil, err
	}
	if in.Link == nil {
		return nil, errs.Field("link", "link is required.")
	}
	ctx = writing(ctx, in.Reason)
	if _, err := t.svc.RemoveLink(ctx, id, *in.Link); err != nil {
		return nil, err
	}
	return t.issue(ctx, id)
}
