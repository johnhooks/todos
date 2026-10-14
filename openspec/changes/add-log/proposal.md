## Why

When something goes wrong there is nothing to look at: `internal/logging` builds a logger on stderr but nothing calls it, internal errors carry their detail to the caller and stop there, and the CLI, MCP server and web page will each run as short or separate processes whose stderr is easily lost. A log file next to the database gives one place that records what every process did and why it failed.

## What Changes

- A structured log file, `todos.log`, in the same directory as the database, written as one JSON object per line. Every process (CLI, MCP server, web server) appends to it.
- Each store operation is logged with its name, the ids it touched, its outcome (changed, unchanged, or the error code) and how long it took. An internal error is logged once, with its full detail.
- Opening the store logs the database path and any schema upgrade applied.
- `TODOS_LOG_LEVEL` sets the level (`debug`, `info`, `warn`, `error`; default `info`). Successful reads are logged at `debug`.
- The log records operations, not content: no titles, notes, comments or other field values. The record of what changed is history (`add-history`).
- When the file passes 10 MB it is rotated once to `todos.log.1` on the next start.
- The roadmap's planned `add-app-log` row becomes `add-log`.

Not in this change: logging by the CLI, MCP and web layers themselves (each adds its own lines as it is built); shipping logs anywhere.

## Capabilities

### New Capabilities
- `logging`: where the log file lives, its format and levels, what each operation records, what it must not contain, and rotation.

### Modified Capabilities
None.

## Impact

- `internal/logging`: opens the log file next to the database, parses the level, rotates.
- `internal/store`: `Store.write`, `Open` and the read methods log through the logger on the context.
- `cmd/todos`: opens the log at start and puts the logger on the context.
- `docs/roadmap.md`: phase 1 row.
- No new dependencies.
