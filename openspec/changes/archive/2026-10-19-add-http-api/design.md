## Context

See proposal.md for why, and the specs for the behaviour. The store's 27 operations sit behind `store.Service`; errors are `errs.Error` values with a code, a safe message and a field; where a write came from and why travel in its context (`store.WithVia`, `store.WithReason`), and the store checks both. Views are read from JSON by `query.ParseView`, with `encoding/json/v2` refusing unknown and repeated keys and naming them. The command line opens the store lazily in `app.open`, logs to `todos.log` beside the database, and its `--json` output uses its own lossy types on purpose.

## Goals / Non-Goals

**Goals:**
- An HTTP API over `store.Service` that meets the `http-api` spec.
- A client that implements `store.Service` over that API faithfully enough that every command line test passes against a server.

**Non-Goals:**
- Sign-in, TLS and listening beyond loopback: `add-auth` and `deploy-server`.
- MCP: `add-mcp-server` adds it beside the API, over the same interface.

## Decisions

### One package, `internal/httpapi`

The server, its JSON types and the client live together: they share the types, change together, and are tested against each other. `cli` builds the server for `todos serve` and the client for `TODOS_SERVER`.

Alternative: separate `server`, `client` and `wire` packages. More imports for no separation, since one binary links all three.

### The API's JSON types are complete, and separate from `--json`

The command line's JSON types omit empty fields and leave out some of a link's, so scripts read a stable, small shape. The client must rebuild each store record whole, or `todos show` against a server would lose detail, so the API has its own types: every field of `Issue`, `IssueDetail`, `Link`, `Comment`, `Relation`, `Project`, `LabelCount`, `Changeset` and `Change`, with explicit nulls, `none` for no priority, and RFC 3339 UTC times. Each type converts both ways, and a test fills every field of each store record, sends it through JSON and back, and expects it unchanged, so a field added to a store type without the API fails.

Alternative: reuse the `--json` types. Rejected: lossy, and changing them would change what scripts read.

### Routing on the standard `ServeMux`

Each route is a method pattern, `GET /api/issues/{id}`, so `r.PathValue` gives the path parameters, unescaped, which is how a label named `team/backend` arrives whole. The mux's own 405 and 404 bodies are plain text, so a request no route takes is answered by the server instead: it asks the mux whether another method would match the path, answering 405 in the error shape with an `Allow` header naming those methods, or 404 when none would. Handlers return a status, a body and an error, and only the server writes the answer. `r.Pattern` names the matched route for the request log, so the log never holds a raw path or query.

### Strict bodies

Bodies are read with `http.MaxBytesReader` at 1 MiB and decoded with `encoding/json/v2` refusing unknown members, as `query.ParseView` does, with its errors mapped the same way to `errs.Field` naming the key. A patch field is an optional type that tells absent, null and a value apart; null becomes the store's "clear" (an empty string, `PriorityNone`, or 0 for an id), and a field that cannot be cleared refuses null. Path ids go through one parser: decimal digits, no sign, no leading zero, within `int64`.

Alternative: `encoding/json` v1 with `DisallowUnknownFields`. It does not reject a repeated key, which the spec requires.

### One interface per kind of record

`store.Service` was one interface of 27 operations. It is split into `store.Issues`, `Comments`, `Labels`, `Links`, `Relations`, `Projects` and `History`, and `Service` embeds them all. A caller takes the piece it uses: the command line's helpers for labels take `store.Labels`, for relations `store.Relations`, and so on. The command line and the server still take the whole `Service`, since each offers every operation, and so does the client, which stands in for a store. The store keeps one type behind them all: its operations share a transaction and the issue's history, so splitting it would only move code.

Alternative: one store type per kind of record, each with its own repository. The interfaces give callers the same narrow view without dividing what the store shares.

### One JSON package: `encoding/json/v2`

The server, the client and the rest of the project encode and decode with `encoding/json/v2`. The client marshals the same typed bodies the server decodes, the optional type writing null for a cleared field and `omitzero` leaving out an absent one, so no request is built from a loose map. The command line's `--json` output is written with v2 options that keep it byte for byte as before: keys in order, and `<`, `>`, `&`, U+2028 and U+2029 escaped. Its numeric fields that v1's `omitempty` dropped at zero now say `omitzero`, which v2 needs. `json.Number` stays as the type views keep numbers in, since v2 reads and writes it as a number.

### Entry point and reason

The server puts the body's `via`, or `api`, and its `reason` on the request's context with `store.WithVia` and `store.WithReason`; the store checks them as it does for every write, so a bad value comes back as invalid, naming `via` or `reason`. The client reads them from its context with new exported readers, `store.ViaOf` and `store.ReasonOf`, and sends them in each write's body, so the command line's `cli` and `--reason` reach the server unchanged.

### Answering with the record

A write answers with what its store operation returns: a comment write with the comment, a link write with the link, a removed link as it was. A write that returns nothing, such as a label, relation or issue delete, is followed by a read of the issue or project it changed. The Worker answered every comment and link write with the issue instead, but then the client could not return what `store.Service` returns without reading the issue before and after, and a deleted comment, which the issue no longer shows, could not be returned at all. `DeleteComment` and `RestoreComment` return the comment, as `AddComment` already does, so the server has it to send. A purge answers 204.

### Serving

`todos serve` is a command of the command line, so it opens the database and the log as every command does, and it serves the local database whatever `TODOS_SERVER` says. It refuses a host that is not loopback before opening anything. The `http.Server` has read-header, read, write and idle timeouts, and `signal.NotifyContext` drives a shutdown that waits up to 10 seconds before the database closes. Requests are logged once each by a wrapper that records the status.

### The client

`httpapi.Client` implements `store.Service` with a base URL and an `http.Client` with a timeout. An error body becomes an `errs.Error` with its code, message and field, marked safe, so the command line reports it exactly as a local one. A filter error's `filter` member, the filter's index and the detail alone, becomes the `query.FilterError` cause the store gave, so the command line names the flag that made the filter, as it does locally, without reading the message's text. An internal error from the server wraps `httpapi.ErrServer`, and the command line, finding it, says the detail is in the server's log; a failure to reach the server is unexpected, logged locally, and reported with the local log's path. `app.open` builds the client when `TODOS_SERVER` is set, refusing a URL that is not `http` or `https`, or `http` to a host that is not loopback; building it sends nothing, so help and `--version` still contact no one.

### Tests

- Server tests run each route against a real store in a temporary file, through `httptest`.
- A contract test runs the same sequence of operations against `*store.Store` and against the client talking to a server over another store, and expects the same records and errors from both.
- The command line's tests run again against a server: a helper starts one over the test's database and sets `TODOS_SERVER`, so every scenario is checked both ways.
- Request bodies are checked by a table of refusals rather than a fuzz test: the decoder maps every error the JSON package returns to an invalid error, so a fuzz test of it could not fail.

## Risks / Trade-offs

- [The server's time zone decides what a date means] → A view's `on 2026-10-14` and today's snoozes are read in the server's zone, as the store reads them locally. The command line computes relative dates, such as `--due tomorrow`, itself and sends a date. `deploy-server` sets the server's zone to the owner's.
- [The API's types drift from the store's] → The round-trip test fails for a field missing from either side.
- [Running every command line test twice doubles their time] → They take about 20 seconds now; if that grows, the server run can move behind the race build, as other slow tests are.
- [A wrong method or path answers in the mux's plain text] → Each route's 405, with its `Allow` header, and the 404 are tested route by route.

## Migration Plan

None for data. `DeleteComment` and `RestoreComment` change their return type inside the binary; the command line does not call them. Reverting is reverting the commit.
