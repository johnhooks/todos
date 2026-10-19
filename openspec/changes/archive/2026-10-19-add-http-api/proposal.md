## Why

The list has to reach every device and agent, which means a server holding the database. `add-service-interface` put the store's operations behind one interface; this change puts an HTTP API in front of it and lets the command line use that API, so the same commands work on a local file or against a server. MCP and sign-in build on the server this adds.

## What Changes

- `todos serve` runs an HTTP server over the store: every operation as a JSON route, a health check, views in the `view` query parameter, and one error shape. The contract starts from the parked Worker's `HTTP API`, `Error shape`, `Health endpoint`, `Lists take a view` and `RPC inputs` requirements, adapted to the Go app.
- Request bodies are checked strictly: unknown keys, repeated keys and wrong JSON types are refused, naming the field, before anything changes. Path ids are decimal digits only.
- Responses carry every field of the record, so a client can rebuild it whole; the command line's own `--json` output is unchanged.
- A write records the entry point the request names, or `api`, with its `reason`, so the command line's writes through the server still record `cli`.
- Until sign-in exists, `todos serve` listens only on a loopback address and refuses any other.
- An HTTP client implements the store's interface, so with `TODOS_SERVER` set the command line sends every command to that server instead of opening a database file. An internal error on the server is reported without its detail, which stays in the server's log.
- `store.Service` is split into one interface per kind of record (`store.Issues`, `Labels`, `Projects` and the rest), which it embeds, and each command helper takes only the piece it uses.
- Deleting or restoring a comment returns the comment, as adding one does. Comment and link writes answer with the comment or link, unlike the Worker's issue, so the client returns what the store would.

## Capabilities

### New Capabilities

- `http-api`: the JSON HTTP API `todos serve` provides: serving and its address, health, routes, request and response bodies, path ids, views, errors, entry points, and the request log.

### Modified Capabilities

- `cli`: `Commands` gains `serve`; `Database and entry point` gains `TODOS_SERVER`, sending every command to a server; `Errors and exit codes` covers an internal error on the server and a server that cannot be reached.

## Impact

- New `internal/httpapi`: the server, its JSON types, and the client.
- `cmd/todos` and `internal/cli`: the `serve` command, and choosing the store or the client in `app.open`.
- `internal/store`: `DeleteComment` and `RestoreComment` return the comment; exported readers for the entry point and reason carried in a context.
- No schema change and no new dependency: the server uses the standard library's `net/http` and `encoding/json/v2`, which the view parser already used. The rest of the project moves to `encoding/json/v2` as well, with the command line's JSON output unchanged.
