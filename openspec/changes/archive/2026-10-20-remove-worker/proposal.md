## Why

The Cloudflare Worker port has been parked since the app came back to Go, and nothing new is built there. It no longer matches the Go app: it has no MCP, no default page size, the old view names and the old error codes. Yet its code and its `worker` spec turn up in every search of the specs and the code, it doubles `make check` and makes it need Node and pnpm, and a change has to say it leaves the Worker alone. Git history keeps it for anyone who wants it back.

## What Changes

- `worker/` is deleted, with its `worker` spec.
- `make check` runs only the Go checks, and needs neither Node nor pnpm; `worker-install` and `worker-dev` go.
- `go.mod` drops `ignore ./worker`, and `.air.toml` drops `worker` from the directories it skips.
- The README describes the Go app only.
- The roadmap's Worker phase and the MCP server plan say the Worker was removed and where to find it in git history; why it was built and why the app came back to Go stay as written.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `worker`: every requirement removed, so the capability goes.

## Impact

- `worker/`, `openspec/specs/worker/`.
- `Makefile`, `go.mod`, `.air.toml`, `README.md`, `docs/roadmap.md`, `docs/plans/mcp-server.md`.
- No change to the Go store, the command line, the HTTP API or MCP. No spec but `worker` names the Worker, so no other spec changes.
- The archived Worker changes stay in `openspec/changes/archive/` as history.
