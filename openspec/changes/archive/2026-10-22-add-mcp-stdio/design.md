## Context

See proposal.md for why, and the specs for the behaviour. `mcpserver.New` builds one `mcp.Server`, with the instructions, the tools-only capabilities and the nine tools, and wraps it in the SDK's stateless Streamable HTTP handler. The tools take the logger from their context for the tool log, and `writing` puts entry point `mcp` on each write's context. In `internal/cli`, `open` returns the store, or an HTTP client when `TODOS_SERVER` is set; every command's context carries entry point `cli` and any `--reason`; `serve` gives each request a context of its own holding only the logger, so neither reaches its writes. `main` opens the log beside the database path and writes to standard error only when there is no path, never to standard output. The SDK's `IOTransport` speaks newline-delimited JSON-RPC over any reader and writer, and `Server.Run` blocks until the client closes the connection or its context ends. `make check` runs the command line's tests a second time against a server.

## Goals / Non-Goals

**Goals:**
- `todos mcp` as the `mcp` spec's "Serving MCP over stdio" describes, for a client that launches its server.
- The same tools, instructions and rules as over HTTP, from the same code.

**Non-Goals:**
- Any change to `todos serve` or `/mcp`.
- A flag naming the database or server; `TODOS_DB` and `TODOS_SERVER` already do, and a client's server entry can set them.
- Registering the command with any client; the README shows the configuration.

## Decisions

### One server, two transports, both in `internal/mcpserver`

The construction in `New` moves into one function that returns the `mcp.Server`. `New` wraps it for HTTP as today, and a new `Serve(ctx, svc, version, in, out)` runs it over `IOTransport` until the session ends. The SDK stays behind `internal/mcpserver`, as `add-mcp-server` decided, so changing it still touches one package.

Alternative: export the `mcp.Server` and let `cli` choose the transport. That spreads the SDK into the command line for one line of saving.

### `IOTransport` over the command's input and output

`Serve` takes a reader and a writer, and the command passes its own standard input and output, wrapped as closers that do nothing, since the process owns the files. Tests then drive `todos mcp` through `Execute`, with lines on its input and a buffer for its output, as every command-line test does.

Alternative: the SDK's `StdioTransport`, which is fixed to `os.Stdin` and `os.Stdout` and so could only be tested in a child process.

The SDK's 16 MiB line limit stays. The HTTP API's 1 MiB body limit guards a port anything on the machine can reach; standard input comes only from the client that launched the process.

### The list reached as every command reaches it

The command calls `open`, so it runs on the database `TODOS_DB` names, or through the HTTP client when `TODOS_SERVER` is set. Through the client, a write's entry point still arrives as `mcp`: `writing` sets it on the context, and the client sends the context's entry point and reason with each write. Each write's answer, read after it, costs a second request there.

### A context of its own

`Run` gets a context holding the command's logger and nothing else, cancelled on an interrupt or `SIGTERM`, as `serve` gives its requests. The command's entry point `cli` and its `--reason` would otherwise reach every write: `writing` replaces the entry point but adds a reason only when the tool call gives one. When the input closes, `Run` returns and the command exits 0; an interrupt cancels the context, `Run` closes the session, and the command exits 0.

### Nothing on standard output but protocol messages

`serve` prints where it listens; `mcp` prints nothing of its own, since every byte on standard output is read as protocol. A failure before the session starts, such as a refused `TODOS_SERVER`, goes to standard error with the usual exit code, before any protocol output. The logger already never writes to standard output.

### Capabilities as over HTTP

The stdio server is the same `mcp.Server`, so it advertises tools alone. A persistent connection could carry list-change notifications, but the tools never change while a process runs.

## Risks / Trade-offs

- [A stdio process on the local file while `todos serve` runs on it] → The command line already does this; the store opens SQLite in WAL mode with a busy timeout and immediate write transactions.
- [Through `TODOS_SERVER`, the server is down] → Each tool call answers an internal error, with the detail in the local log, as other commands report an unreachable server.
- [A process outlives its client] → It exits when its standard input closes, which happens when the client exits.
- [Input closes while requests are unanswered] → The SDK cancels requests still in flight when its input ends, so they go unanswered. MCP clients close the input only to end a session, so the command does not hold back the end of input to answer them.
- [A connected client keeps an old binary] → A stdio server is relaunched by its client; a new session runs the new build.

## Tests

Following `docs/testing.md`, the command line owns `todos mcp`, so its scenarios are tested in `internal/cli`:

- A new `internal/cli/mcp_test.go` runs `todos mcp` through `Execute`, with JSON-RPC lines on standard input: the Tools over stdio, Write over stdio and Command's reason not recorded scenarios, the last two reading history from the database file. `make check`'s second run against a server covers the `TODOS_SERVER` half of Write over stdio with the same test.
- Stopped by an interrupt follows `TestServeStopsOnASignal`: standard input held open, the command interrupted once it has answered `initialize`.
- Not tested again: the tools' arguments, results, errors, annotations and instructions (`internal/mcpserver`, over HTTP, on the same `mcp.Server`), and how `open` picks a database or server (`TestCommandAgainstAServer`).

## Migration Plan

None for data. A client uses the command by naming it in its server configuration, for example `{"command": "todos", "args": ["mcp"]}`, with `TODOS_DB` or `TODOS_SERVER` in its environment. Reverting is reverting the commit.
