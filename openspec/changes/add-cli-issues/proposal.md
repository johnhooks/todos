## Why

The store holds the whole data model, but the only way to reach it is from Go tests; `todos` itself prints its version and nothing else. A command line is the first layer that makes the list usable: John can add and close items from a terminal, and a Claude session can read and write the list with its existing shell access before the MCP server exists.

## What Changes

- `todos` gains commands built with cobra. Issues use flat verbs; projects sit under `todos project`.
- Issues: `add`, `list`, `show`, `edit`, and the status shortcuts `done`, `drop`, `reopen` and `wait`.
- Comments and labels: `comment`, `label`, `unlabel` and `labels`.
- Deleting: `rm`, `restore` and `purge` for issues; `purge` asks for `--yes`.
- Projects: `project add`, `list`, `show`, `edit`, `rm`, `restore` and `purge`. A project is named by id or by name.
- Every command prints readable text, or JSON with `--json`, so scripts and Claude sessions can parse it.
- Writes record `cli` as their entry point in history, and `--reason` attaches a reason.
- Failures print the store's safe message and exit non-zero; an internal error points at the log file. Usage errors exit 2.
- Each command is logged with its name, exit code and duration.
- **BREAKING**: the version flag becomes `--version`; the single-dash `-version` stops working.
- The roadmap's `add-cli-issues` row is widened to match.

Not in this change: links on the command line and URLs given to `add` (`add-cli-links`); `todos history`; deleting comments; labels on `add`; colour, paging or an interactive editor.

## Capabilities

### New Capabilities
- `cli`: the `todos` commands for issues, comments, labels and projects, their text and JSON output, errors and exit codes, and what each write records.

### Modified Capabilities
None. The store's rules are unchanged; the CLI only calls them.

## Impact

- New dependency: `github.com/spf13/cobra` (and `github.com/spf13/pflag`).
- New package `internal/cli`; `cmd/todos/main.go` becomes a thin wrapper that opens the log and runs the root command.
- `internal/store` is unchanged; the CLI uses its public API, `WithVia` and `WithReason`.
- `docs/roadmap.md`: the `add-cli-issues` row.
- Depends on `add-log` being applied: the CLI puts the log's logger on the context.
