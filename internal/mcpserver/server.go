// Package mcpserver is the MCP server todos serve mounts at /mcp and todos
// mcp runs over stdio: tools for agents over the same service as the command
// line and the HTTP API.
package mcpserver

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/logging"
	"todos/internal/store"
)

const instructions = `This is the owner's todo list: follow-ups, commitments and loose ends from reviews and conversations. Someday holds uncommitted possibilities; set work aside only when the owner asks.

Call list_todos to read the list. With no view it returns the open, doing and waiting issues that are not snoozed, most urgent first; a view filters, searches, sorts and pages it. Call get_todo with an issue's id for its details and connections, and history true for its trail.

Call add_todo when the owner commits to a follow-up, or when the session leaves something the owner must do later:
- First look for an existing item by its link, with list_todos filtering on link, status is_any [open, doing, waiting, someday, done, dropped] and snoozed is_any [true, false], and change that one instead.
- Link where it came from: the pull request, ticket, thread or file.
- Give a one-line title that says what to do.
- When the next move belongs to someone else, set status waiting and waiting_on to the people it belongs to.
- Give the session's repository or directory as source.

When changing an item with update_todo, pass the revision last read as if_revision; on issue_stale, reread and re-evaluate the edit, never blindly retry. Never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more. Pick an item for today with today, or set it doing, only when the owner asks.

Record events with add_comment, or as comment on update_todo if it changes; not in notes. update_comment only corrects.

People are who items wait on or are owed to. waiting_on and owed_to take person ids, so find each person with list_people first, by email or another id, and add them with add_person only when no one matches. When a session learns someone's GitHub login, Linear id or Slack id, add it with update_person, giving that service's whole list with the new id in it. To change a person's notes or ids, pass their revision as if_revision; on person_stale, reread and re-evaluate the edit, never blindly retry.`

// Service is what the tools use of the list.
type Service interface {
	store.Issues
	store.Comments
	store.Labels
	store.Links
	store.Projects
	store.People
	store.History
}

// New returns the MCP endpoint over svc. It is stateless, each request
// standing alone, so a client keeps working when the server restarts.
func New(svc Service, version string) http.Handler {
	s := newServer(svc, version)
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

// Serve runs one MCP session over in and out, one JSON-RPC message per line,
// until in ends or ctx is done. Either is a normal end. The caller owns in
// and out, so the session never closes them.
func Serve(ctx context.Context, svc Service, version string, in io.Reader, out io.Writer) error {
	err := newServer(svc, version).Run(ctx, &mcp.IOTransport{Reader: io.NopCloser(in), Writer: nopCloser{out}})
	if ctx.Err() != nil {
		return nil
	}
	return err
}

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// newServer builds the server both transports run.
func newServer(svc Service, version string) *mcp.Server {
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
	add(s, addTodoTool, t.addTodo)
	add(s, updateTodoTool, t.updateTodo)
	add(s, addCommentTool, t.addComment)
	add(s, updateCommentTool, t.updateComment)
	add(s, addLinkTool, t.addLink)
	add(s, removeLinkTool, t.removeLink)
	add(s, listLabelsTool, t.listLabels)
	add(s, addLabelTool, t.addLabel)
	add(s, removeLabelTool, t.removeLabel)
	add(s, listPeopleTool, t.listPeople)
	add(s, addPersonTool, t.addPerson)
	add(s, updatePersonTool, t.updatePerson)
	// The SDK's own Logger is left unset: nothing promises its entries hold
	// no record content.
	return s
}

type tools struct{ svc Service }

// handler runs a tool on its raw arguments and returns the JSON to answer.
type handler func(ctx context.Context, args []byte) ([]byte, error)

var (
	readOnly    = &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}
	adds        = &mcp.ToolAnnotations{DestructiveHint: new(false), OpenWorldHint: new(false)}
	destructive = &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)}
)

// add registers h as tool t. A refusal or failure answers as a tool error,
// not a protocol error, so the model sees it and can correct its call.
func add(s *mcp.Server, t *mcp.Tool, h handler) {
	s.AddTool(t, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		start := time.Now()
		log := logging.LoggerFromContext(ctx)
		body, err := h(ctx, req.Params.Arguments)
		outcome := "ok"
		if err != nil {
			outcome = string(errs.CodeOf(err))
			if outcome == string(errs.Internal) {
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

// writing returns ctx for a write: entry point mcp, and the agent's reason
// when it gives one, which the store checks before anything changes.
func writing(ctx context.Context, reason *string) context.Context {
	ctx = store.WithVia(ctx, "mcp")
	if reason != nil {
		ctx = store.WithReason(ctx, *reason)
	}
	return ctx
}

// sourced records the session's repository or directory in the write's entry
// point, mcp:<source>, so its changes and comments show which session made
// them. It runs after writing, whose plain mcp it replaces.
func sourced(ctx context.Context, source *string) (context.Context, error) {
	if source == nil {
		return ctx, nil
	}
	v := strings.TrimSpace(*source)
	if v == "" {
		return ctx, nil
	}
	if err := store.CheckVia("mcp:" + v); err != nil {
		return ctx, errs.Field("source", "source must be one line of plain text.")
	}
	return store.WithVia(ctx, "mcp:"+v), nil
}

// objectSchema is a tool's input schema: an object of props, refusing any
// other key, as read does.
func objectSchema(props map[string]any, required ...string) json.RawMessage {
	schema := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	data, err := json.Marshal(schema)
	if err != nil {
		panic(err)
	}
	return data
}

// encoded turns a failure to write a result into an internal error.
func encoded(body []byte, err error) ([]byte, error) {
	if err != nil {
		return nil, errs.Unexpected(err)
	}
	return body, nil
}
