## Why

Agents are the main way items reach the list and get read back, and today they can only do that by shelling out to `todos`. `add-http-api` put a server in front of the store; this change adds MCP beside it, read-only first, so the Go MCP SDK is proven against Claude Code before writes, sign-in and a deploy depend on it. It is the first of two changes: `add-mcp-write` adds the write tools and the capture rule.

## What Changes

- `todos serve` serves MCP at `/mcp` beside the HTTP API, over Streamable HTTP, stateless, with the official Go MCP SDK. It sits behind the server's existing loopback `Host` check, cross-origin check, body limit and request log, so it needs no sign-in while the server is loopback only.
- Two read tools over the service, both marked read-only:
  - `list_todos` takes an optional view, read exactly as the HTTP API and `--view` read one, and returns the page: items, totals and the view as applied.
  - `get_todo` takes an issue id and returns the issue with its parent, sub-issues, links, comments and relations, so one call gives an agent everything connected to it.
- Results are JSON with the HTTP API's snake_case field names, as structured content and as text. A store error comes back as a tool error carrying the HTTP API's error shape; an internal error's cause is logged, never sent.
- Tool arguments are checked as strictly as request bodies: an unknown or repeated key, or a value of the wrong JSON type, is refused as invalid, naming it.
- The server's MCP instructions say what the list is and how to ask for a view, so a connected session knows how to use it without a `CLAUDE.md` entry.
- Each tool call is logged with the tool's name, outcome and duration, and no arguments.
- The first task tries the SDK against Claude Code with one tool. If it does not hold up, the change stops and is revised before anything else is built.
- `README.md` says how to register the server with Claude Code.

## Capabilities

### New Capabilities

- `mcp`: the MCP server `todos serve` provides at `/mcp`: transport and protection, the tools and their arguments, results, errors, instructions and the tool log.

### Modified Capabilities

- `cli`: `Commands` says `serve` runs the MCP server as well as the HTTP API.

## Impact

- New `internal/mcpserver`: the MCP server, its tools, their argument decoding and result types.
- `internal/httpapi`: a way to mount another handler on the server's mux, so `/mcp` passes the same checks and request log as every route.
- `internal/cli`: `todos serve` mounts `/mcp`; its help and start-up line mention MCP.
- New dependency: `github.com/modelcontextprotocol/go-sdk`, with its own dependencies (`google/jsonschema-go`, `segmentio/encoding`, `golang-jwt`, `x/oauth2` and others), which the SDK pulls in whether or not its auth packages are used.
- No store, schema or HTTP API change. The roadmap moves the capture rule from this change to `add-mcp-write`, since it needs `add_todo`.
