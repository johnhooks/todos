// Package mcpserver is the MCP server todos serve mounts at /mcp: tools for
// agents over the same service as the command line and the HTTP API.
package mcpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/logging"
	"todos/internal/store"
)

const instructions = `This is the owner's todo list: the follow-ups, commitments and loose ends that come out of reviews, investigations and conversations. Each item is an issue, which can link to the pull request, ticket, thread or file it came from, wait on someone, and have sub-issues.

Call list_todos to read the list. With no view it returns the open and waiting issues that are not snoozed, most urgent first; a view filters, searches, sorts and pages it. Call get_todo with an issue's id for the issue with everything connected to it: its parent, sub-issues, links, comments and relations.`

// New returns the MCP endpoint over svc. It is stateless, each request
// standing alone, so a client keeps working when the server restarts.
func New(svc store.Issues, version string) http.Handler {
	s := mcp.NewServer(&mcp.Implementation{Name: "todos", Version: version}, &mcp.ServerOptions{
		Instructions: instructions,
		// Tools alone, without listChanged or logging: the server sends no
		// notifications, so a client has no reason to hold a listening
		// request open, which the server's write timeout would cut.
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	t := tools{svc: svc}
	add(s, listTodosTool, t.listTodos)
	add(s, getTodoTool, t.getTodo)
	// The SDK's own Logger is left unset: nothing promises its entries hold
	// no record content.
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

type tools struct{ svc store.Issues }

// handler runs a tool on its raw arguments and returns the JSON to answer.
type handler func(ctx context.Context, args []byte) ([]byte, error)

var readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}

// add registers h as tool t. A refusal or failure answers as a tool error,
// not a protocol error, so the model sees it and can correct its call.
func add(s *mcp.Server, t *mcp.Tool, h handler) {
	s.AddTool(t, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		start := time.Now()
		log := logging.LoggerFromContext(ctx)
		body, err := h(ctx, req.Params.Arguments)
		outcome := "ok"
		if err != nil {
			outcome = errs.CodeOf(err)
			if outcome == errs.CodeInternal {
				log.LogAttrs(ctx, slog.LevelError, "tool failed", slog.String("tool", t.Name), slog.Any("err", err))
			}
			body = httpapi.EncodeError(err)
		}
		// The tool's name, never its arguments, which can hold titles and
		// search text.
		log.LogAttrs(ctx, slog.LevelInfo, "tool", slog.String("tool", t.Name),
			slog.String("outcome", outcome), slog.Duration("duration", time.Since(start)))
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: string(body)}},
			StructuredContent: json.RawMessage(body),
			IsError:           err != nil,
		}, nil
	})
}

// encoded turns a failure to write a result into an internal error.
func encoded(body []byte, err error) ([]byte, error) {
	if err != nil {
		return nil, errs.Unexpected(err)
	}
	return body, nil
}
