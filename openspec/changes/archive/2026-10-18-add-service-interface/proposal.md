## Why

The next changes give the list two more ways in, an HTTP API and MCP, and let the command line work against a server as well as a local file. Each needs the store's operations as one surface it can call, and the command line needs to run on either the store or an HTTP client. Today it cannot: it holds a `*store.Store` and names that concrete type in about ten helper signatures and in the method expressions that wire its commands, such as `(*store.Store).AddLabel`.

## What Changes

- A `Service` interface in package `store` holding the store's 27 operations: adding, reading, listing, updating, deleting, restoring and purging issues, comments and projects; labels, links and relations; the label list and history. `*store.Store` satisfies it, checked at compile time.
- The command line holds and passes a `store.Service` instead of a `*store.Store`. Opening and closing the database stay with the command line, outside the interface.
- No behaviour changes: every command, output, error, exit code and log line stays as it is, and the existing tests run unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a refactor; no requirement changes, so the change sets `skip_specs: true`.

## Impact

- `internal/store`: a new file declaring `Service`.
- `internal/cli`: the app's store field and `open`, the helpers that take the store, and the command wiring that names its methods.
- No new package, dependency, schema or spec change. `add-http-api` and `add-mcp-server` build on the interface.
