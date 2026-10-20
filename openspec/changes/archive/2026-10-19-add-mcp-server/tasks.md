## 1. Try the SDK

- [x] 1.1 Add `github.com/modelcontextprotocol/go-sdk` v1.8.0, a first `httpapi.Server.Mount`, and an `internal/mcpserver` with `get_todo` alone, mounted at `/mcp` by `todos serve`; run it on a scratch database (`TODOS_DB` set inline), connect Claude Code to it over HTTP through a scratch `--mcp-config`, and call `get_todo` from a Claude Code session; verify the call answers, the cross-origin check refuses nothing Claude Code sends, and a tool log entry, written through the request context's logger, reaches the scratch database's `todos.log`, so the request's context reaches the handler. If any check fails, stop and revise this change before going on

## 2. The API server

- [x] 2.1 Finish `Server.Mount`, registering a handler on the mux behind the body limit, host check, cross-origin check and request log; verify the Behind the server's protection scenario with one test beside `TestLocalRequestProtection` that a mounted handler is refused for a rebound host and a cross-site POST, and that its request is logged
- [x] 2.2 Export encoders for an issue with its connections, a page of issues and an error body, written with the options the API's answers use; verify `TestRecordsSurviveTheirJSON` and `TestErrors` still pass, which prove the shapes, with no new test

## 3. The MCP server

- [x] 3.1 Write `mcpserver.New(svc store.Issues, version string)`: one `mcp.Server` with the instructions and the tools capability alone, wrapped in the streamable handler with `Stateless` and `JSONResponse`, and the SDK's logger left nil; verify the Tool list, Nothing to listen for, Annotations, Call without a session and Instructions sent scenarios
- [x] 3.2 Write the argument reader: `encoding/json/v2` refusing unknown members, repeated keys refused, errors mapped to `errs.Field` naming the key, absent arguments read as an empty object, and `view` kept raw, required to be an object and passed to `query.ParseView`; verify the Unknown argument, Repeated argument, Argument of the wrong type and View as a string scenarios in one table, one row per refusal
- [x] 3.3 Write `get_todo` with its schema and description; verify the Issue with its connections, Unknown issue, Id that is not a whole number above 0 and Same answer as the HTTP API scenarios, the last comparing the tool's structured content and text with `GET /api/issues/{id}` over the same store
- [x] 3.4 Write `list_todos` with its schema and a description built from a table of issue fields and their operators; verify the Default list, Two filters, Error about a filter and Fields named in the description scenarios, the last walking the same table
- [x] 3.5 Return refusals and failures as tool results carrying the API's error body, logging an internal error's cause with the tool's name; verify the Internal failure scenario with a store whose reads fail, as `TestInternalFailure` builds one
- [x] 3.6 Log each tool call once with its name, outcome and duration; verify the Logged call scenario

## 4. Serving

- [x] 4.1 Mount `mcpserver.New` at `/mcp` in `todos serve`, and mention MCP in its help and start-up line; verify with one assertion in `internal/cli/serve_test.go` that a running server answers an `initialize` on `/mcp`, and that the existing Help test still passes
- [x] 4.2 Connect Claude Code, through a scratch `--mcp-config`, to the built binary on a scratch database, and call `list_todos` with a view and `get_todo`; verify both answer in the session as the specs describe

## 5. Wrap up

- [x] 5.1 Add the MCP server, its tools and the `claude mcp add --scope user --transport http todos http://127.0.0.1:8090/mcp` registration to `README.md`, and mark the change on `docs/roadmap.md`; verify both read correctly
- [x] 5.2 Run `go mod why` on the SDK's new dependencies and `make check`; verify only the SDK pulls them in and the check passes
