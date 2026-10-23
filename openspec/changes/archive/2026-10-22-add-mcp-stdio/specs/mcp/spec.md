## ADDED Requirements

### Requirement: Serving MCP over stdio
`todos mcp` SHALL serve MCP over its standard input and output, one JSON-RPC message per line, with the tools, instructions and capabilities served at `/mcp`. A process SHALL hold one session, which the client starts with `initialize`, and SHALL exit 0 when its standard input closes or it is interrupted. It SHALL reach the list as every other command does: the database `TODOS_DB` names, or the server `TODOS_SERVER` names. Its standard output SHALL carry nothing but protocol messages. Its writes SHALL record entry point `mcp`, with a reason only when the tool call gives one; the command's own `--reason` SHALL NOT be recorded.

#### Scenario: Tools over stdio
- **WHEN** `todos mcp` reads an `initialize` and a `tools/list` on its standard input, and the input closes once both are answered
- **THEN** it answers both on standard output, with the instructions and exactly the tools `Tools` names, every line it writes is a JSON-RPC message, and it exits 0

#### Scenario: Write over stdio
- **WHEN** `add_todo` is called through `todos mcp`, on a local database or with `TODOS_SERVER` naming a running server
- **THEN** that list holds the issue, recorded with entry point `mcp`

#### Scenario: Command's reason not recorded
- **WHEN** `todos mcp --reason batch` is run and `add_todo` is called through it with no `reason`
- **THEN** the issue's changeset has entry point `mcp` and no reason

#### Scenario: Stopped by an interrupt
- **WHEN** `todos mcp` is interrupted while its standard input is still open
- **THEN** it exits 0
