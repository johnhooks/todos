# todos

A personal list of follow-ups, modelled loosely on Linear: issues and
sub-issues, projects, labels, links to pull requests, tickets and threads,
comments, priority and snooze. One SQLite file, read and written through a
single Go store. A CLI, an MCP server for Claude sessions, and a web page
come next; see `docs/roadmap.md`.

```shell
make build   # ./todos
make test    # go test ./...
```

The database lives at `~/.local/share/todos/todos.db`. Set `TODOS_DB` to use
another file. `TODOS_LOG_FORMAT=json` switches logs on stderr to JSON.

The module needs Go 1.27; an older `go` downloads that toolchain on its own.
