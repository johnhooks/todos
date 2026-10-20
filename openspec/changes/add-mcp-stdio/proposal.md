## Why

MCP is served only over HTTP by `todos serve`, so a client reaches the list only while that server is running. A client that launches its server as a local command, such as Claude Desktop's local servers or a test session given a scratch database, needs nothing running beforehand, and some clients can only launch a command.

## What Changes

- A `todos mcp` command serves the same tools and instructions over standard input and output, one session per process, ending when its input closes or it is interrupted.
- It reaches the list the way every other command does: the database `TODOS_DB` names, or the server `TODOS_SERVER` names, so a local client can still use the one hosted list.
- Its writes record entry point `mcp`, as over HTTP, and take a tool's `reason`, never the command's `--reason`.
- Standard output carries nothing but protocol messages; diagnostics go to the log file, as for every command.
- `todos serve` and its HTTP endpoint are unchanged, and stay how other devices reach the list. `docs/plans/mcp-server.md` gains a note that stdio returns as a local way in, not instead of the server.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp`: a new requirement for serving MCP over stdio through `todos mcp`.
- `cli`: `Commands` gains `mcp`; `Database and entry point` records `mcp`, not `cli`, for writes made through it.

## Impact

- `internal/mcpserver`: the server is built once for either transport; a stdio entry point beside `New`.
- `internal/cli`: the `mcp` command.
- `README.md`, `docs/roadmap.md`, `docs/plans/mcp-server.md`.
- No new dependency; the Go MCP SDK already has the transport. No schema change.
