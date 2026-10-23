## 1. MCP server

- [x] 1.1 Move the server's construction out of `mcpserver.New` into one function, and add `mcpserver.Serve(ctx, svc, version, in, out)` running that server over `IOTransport` until the session ends; verify the existing `internal/mcpserver` tests pass unchanged, which shows `/mcp` still behaves as the `mcp` spec says

## 2. Command

- [x] 2.1 Add `todos mcp`: open the list with `open`, run `Serve` on the command's standard input and output with a context holding only the logger and cancelled on an interrupt or `SIGTERM`, and print nothing of its own on standard output; verify the Tools over stdio scenario in a new `internal/cli/mcp_test.go`, checking every line written is a JSON-RPC message, and add `mcp` to the help row of the command table in `internal/cli/cli_test.go`, which proves the Help scenario
- [x] 2.2 Verify the Write over stdio scenario in `internal/cli/mcp_test.go`: `add_todo` through `todos mcp` stores the issue with entry point `mcp`, read from the database file; `make check`'s run with `TODOS_TEST_REMOTE` repeats it against a server
- [x] 2.3 Verify the Command's reason not recorded scenario in `internal/cli/mcp_test.go`: `todos mcp --reason batch` and an `add_todo` with no `reason` leave a changeset with entry point `mcp` and no reason
- [x] 2.4 Verify the Stopped by an interrupt scenario in `internal/cli/mcp_test.go`, as `TestServeStopsOnASignal` does: standard input held open, the process interrupted once `initialize` is answered, and an exit code of 0

## 3. Try it

- [x] 3.1 Connect Claude Code to the built binary through a scratch `--mcp-config` naming `todos mcp` as a command, with `TODOS_DB` set to a scratch database in its environment, and add and list an item from a session; then do the same with `TODOS_SERVER` naming a scratch `todos serve`; verify both answer, and the scratch server's history records entry point `mcp`

## 4. Wrap up

- [x] 4.1 Add `todos mcp` and a client configuration for it to `README.md`, a note to `docs/plans/mcp-server.md` that stdio returns as a local way in beside the server rather than instead of it, and mark the change on `docs/roadmap.md`; verify they read correctly
- [x] 4.2 Run `make check`; verify it passes
