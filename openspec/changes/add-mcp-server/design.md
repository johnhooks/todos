## Context

See proposal.md for why, and the specs for the behaviour. `todos serve` runs `httpapi.Server`, whose `ServeHTTP` is the one gate every request passes: the 1 MiB body limit, the loopback `Host` check, `http.CrossOriginProtection`, then the mux, then one request log entry. The API's JSON types in `internal/httpapi/json.go` carry every field of a record and are written with `encoding/json/v2`; errors are written in one shape from `errs.Public`, `errs.FieldOf` and `query.FilterError`. Strict JSON reading is done twice already, each with its own error wording: `httpapi.decodeBody` for bodies and `query.ParseView` for views. The official Go MCP SDK is at v1.8.0 and needs Go 1.25; the project is on Go 1.27.

## Goals / Non-Goals

**Goals:**
- MCP at `/mcp` that Claude Code can register and call, meeting the `mcp` spec.
- Proof that the SDK works with Claude Code before `add-mcp-write`, `add-auth` and `deploy-server` build on it.

**Non-Goals:**
- Write tools and the capture rule: `add-mcp-write`.
- Sign-in, MCP authorization metadata and listening beyond loopback: `add-auth` and `deploy-server`.
- Tools for projects, labels, history or link refresh.
- A stdio transport. The plan settled on one long-running server (`docs/plans/mcp-server.md`).

## Decisions

### Try the SDK first

The first task is a spike: the SDK's handler mounted on `todos serve` with `get_todo` only, registered with `claude mcp add --transport http`, and called from a Claude Code session. It checks the three things the rest depends on: stateless mode works with Claude Code, Claude Code sends no `Origin` or `Sec-Fetch-Site` that the cross-origin check would refuse, and the request's context, which holds the logger, reaches the tool handler. If any fails, the change stops and is revised; the fallback is the community `mark3labs/mcp-go`, or writing the small part of the protocol we use.

### Stateless Streamable HTTP, JSON responses

`mcp.NewStreamableHTTPHandler` with `Stateless: true` and `JSONResponse: true`. Each POST gets a temporary session, so there is no session table to lose when launchd restarts the server or a deploy replaces it, and a client never has to reconnect. The SDK answers GET and DELETE with 405 in this mode. JSON responses fit tools that answer at once; nothing streams.

Alternative: sessions. They are needed only for requests from the server to the client, such as sampling or elicitation, and none is planned.

### Mounted on the API server, behind its gate

`httpapi.Server` gains `Mount(pattern string, h http.Handler)`, registering on its mux, and `todos serve` mounts the MCP handler at `/mcp` with no method in the pattern, so the SDK answers its own methods. Every `/mcp` request then passes the same body limit, host check, cross-origin check and request log as the API, and `add-auth` adds its token check in one place. The SDK's own localhost protection stays on; it repeats the host check and costs nothing. Its deprecated `CrossOriginProtection` option is left unset, since the gate already applies one.

Alternative: a new top-level mux in `cli` with the gate moved out of `httpapi`. More churn for the same result, and the gate's tests would move with it.

### Hand-written schemas, arguments read with `encoding/json/v2`

Tools are added with the SDK's low-level `Server.AddTool`, which hands the handler the raw arguments. Each tool has a hand-written input schema, and its handler reads the arguments with `encoding/json/v2` refusing unknown members, as bodies and views are read, mapping the JSON package's errors to `errs.Field` naming the key. The `view` argument is kept as raw JSON, checked to be an object, and passed to `query.ParseView`, so a view means the same thing here as in `--view` and the API. The mapping is a third copy, worded for tool arguments, beside the two that exist; each names its own kind of input, and a shared helper would need a parameter for every message.

Alternative: the SDK's typed `AddTool[In, Out]`. It validates against a schema inferred by `jsonschema-go`, which does not read `encoding/json/v2` tags such as `omitzero`, then decodes with its own decoder, which accepts a repeated key, and words its own errors. Two JSON readers with different rules is what `add-http-api` moved away from.

### Results are the HTTP API's JSON

`httpapi` exports encoders for the three bodies MCP sends, an issue with its connections, a page of issues and an error, written with the options its own answers use. A tool result carries those bytes twice: as structured content, a raw JSON message the SDK passes through, and as one text block. No output schema is declared: it would be a hand-written copy of the record shapes that clients validate against, and MCP does not require one.

Alternative: MCP types of its own, as the command line's `--json` has. Those exist because scripts want a small, stable shape; an agent wants the whole record, which the API already writes. If agents later need a different shape, MCP gets its own types then, with a spec change.

### Errors are tool results

A refused or failed call returns a `CallToolResult` with `IsError` set and the API's error body, never a JSON-RPC error. The model sees a tool error and can correct its call, which it cannot do with a protocol error. Protocol errors, such as an unknown tool or a malformed request, stay with the SDK. An internal error is logged with its cause and the tool's name before the body, which leaves the cause out, is written.

### One package, `internal/mcpserver`

`mcpserver.New(svc store.Issues, version string) http.Handler` builds one `mcp.Server` with the instructions and both tools, and wraps it in the streamable handler. It takes `store.Issues`, the one interface it uses, as other callers do; `add-mcp-write` widens it. The package is not named `mcp`, so it does not clash with the SDK's.

### The description lists the view's fields from one table

`list_todos`'s description is built from a table in the package of each issue field a view can filter on, with its operators and a short note. The test for "Fields named in the description" walks the same table and filters on each field, so a renamed or removed field fails. A field added to the store but not the table is not caught; the store's own refusal names an unknown field, which is how an agent would learn it.

### Logging

Each tool handler is wrapped to log one entry when it finishes: the tool's name, `ok` or the error code, and the duration, at `info`. It uses the logger on the request's context, as the store does. The SDK's own `Logger` option is left nil, since nothing promises its entries hold no record content.

## Tests

Following `docs/testing.md`, MCP tests what MCP adds, in `internal/mcpserver`, against a real store in a temporary file:

- Tool calls go through the handler over `httptest`, with the SDK's client where it can send the call, and as raw JSON-RPC POSTs where it cannot: a repeated key, a call with no `initialize`, and checking response headers.
- Covered here: the tool list and annotations, argument refusals, the view passed whole, results equal to the API's bodies, error results, instructions and the tool log.
- Not tested again: view rules (`list-query`), store rules (`todo-store`) and the gate's checks (`http-api`). One test in `internal/httpapi` shows a mounted handler sits behind the gate, which is the "Behind the server's protection" scenario.
- `todos serve` gets one assertion that `/mcp` answers an `initialize`, so the mount is wired.

## Risks / Trade-offs

- [The SDK is young and its API moves] → Pinned at v1.8.0, tried first, and used through a thin layer, so a change of SDK touches only `internal/mcpserver`.
- [The SDK brings dependencies the binary did not have, such as `jsonschema-go`, `segmentio/encoding`, `golang-jwt` and `x/oauth2`] → Accepted for the official SDK; `go mod why` is checked once so none is pulled in by our own code.
- [A view with no `perPage` returns every match] → The description tells agents to page; a personal list is dozens of items, not thousands.
- [Claude Code might send headers the cross-origin check refuses] → The spike finds out before anything else is built.
- [A tool that takes longer than the server's 30 second write timeout is cut off] → Both tools are single store reads.

## Migration Plan

None for data. Registering is `claude mcp add --scope user --transport http todos http://127.0.0.1:8090/mcp`, written in `README.md`. Reverting is reverting the commit and removing the registration.
