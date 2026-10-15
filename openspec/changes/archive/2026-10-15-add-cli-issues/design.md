## Context

`cmd/todos/main.go` opens the log (`add-log`), puts the logger on a context and parses one flag, `-version`, with the standard `flag` package. `internal/store` exposes every operation the CLI needs: `AddIssue`, `UpdateIssue`, `GetIssue`, `ListIssues`, `AddComment`, `AddLabel`, `RemoveLabel`, `ListLabels`, the delete, restore and purge methods for issues and projects, and `CreateProject`, `UpdateProject`, `GetProject`, `ListProjects`, `ListDeletedProjects`. Its errors are `*errs.Error`; `errs.Public`, `errs.CodeOf` and `errs.FieldOf` give a caller the code, safe message and field. Writes take their entry point and reason from the context (`store.WithVia`, `store.WithReason`). Requirements are in `specs/cli/spec.md`.

## Goals / Non-Goals

**Goals:**
- A thin layer: every rule stays in the store, and the CLI only parses, calls and prints.
- Commands testable in-process against a real temporary database, with no subprocess.
- JSON output stable enough for a Claude session to rely on before the MCP server exists.

**Non-Goals:**
- Sharing output types with the MCP server; that change can move them if it wants the same shape.
- Shell completion scripts, colour, paging.

## Decisions

**Cobra, in `internal/cli`.** cobra gives subcommands, per-command help, flag parsing with long and short forms, and `Changed` to tell an empty flag from a missing one, which `edit` needs to clear fields. The standard `flag` package can do subcommands, as other Go services in the workspace do with one `FlagSet` per command, but it has no help tree and single-dash flags only. `cmd/todos/main.go` keeps opening the log and building the context, then calls `cli.Execute(ctx, args, stdin, stdout, stderr, version)` and exits with its code. Version moves to cobra's `--version`.

**One file per area, constructors with an `app`.** `root.go`, `issues.go` (add, list, show, edit), `status.go` (done, drop, reopen, wait), `notes.go` (comment, label, unlabel, labels), `delete.go`, `projects.go`, `output.go`, `errors.go`. Each command is built by a function taking `*app`, which holds the writers, the `--json` and `--reason` values, and the store. Nothing is global, so each test builds a fresh root.

**The store opens lazily.** Each command that needs the store calls `app.open`, which opens it from `store.Path()` on first use; `Execute` closes it after the command runs. Help and `--version` never call it, so they do not create a database. This replaces the first plan of opening it in the root's `PersistentPreRunE`, which would also have run for commands that never read the store.

**Context carries entry point and reason.** `Execute` wraps the context with `store.WithVia(ctx, "cli")`, and the pre-run adds `store.WithReason` when `--reason` is given. `--reason` is a persistent flag on the root; reads ignore it.

**Ids parsed by the CLI; projects resolved by the CLI.** Positional ids are parsed with `strconv.ParseInt` and a bad one is a usage error. A project argument that parses as a positive integer is an id; anything else is matched against every live project's name ignoring case (`ListProjects` with all statuses). Deleted projects are matched for `project restore` and `project purge` (`ListDeletedProjects`). No match is a `not_found` error made with `errs.New`, so it prints and exits like a store error.

**Dates parsed by the CLI.** `today` and `tomorrow` become `YYYY-MM-DD` from the local clock; anything else is passed through only if it parses as `YYYY-MM-DD`, otherwise an `errs.Field` naming the flag. The store validates again; the CLI check exists so `friday` names `--due` rather than the store's `due_on`. The clock is a field on `app` so tests fix it.

**Several ids, one write each.** `done`, `drop`, `reopen`, `rm`, `restore`, `label`'s and `unlabel`'s names each loop and call the store per item. A failure is printed and the loop continues; the exit code is 1 if anything failed. Making them one transaction would need a store batch API for a convenience the user can repeat.

**Exit codes from error kinds.** `Execute` maps: nil to 0; a `usageError` (wrapping cobra's arg and flag errors through `SetFlagErrorFunc` and the `Args` validators, plus the CLI's own `--yes`, `--on` and empty-edit checks) to 2; anything else to 1. cobra's own errors for an unknown command and a missing required flag are untyped, so the root takes any arguments and reports a leftover one as an unknown command itself, and `wait` checks `--on` itself rather than marking it required. In JSON a usage error has code `usage`. cobra's own error and usage printing is silenced (`SilenceErrors`, `SilenceUsage`) so `Execute` prints every error once, in text or JSON.

**Error text.** A safe error prints `todos: <message>`. An internal error prints `todos: Something went wrong. Details are in <dir>/todos.log.`, the directory being the database's. With `--json` the same goes to stderr as `{"error":{"code":..., "message":..., "field":...}}`. The store has already logged the internal detail, so the CLI does not log it again.

**Output types in `output.go`.** JSON is written from CLI-owned structs with snake_case tags and `omitempty` (`issueOut`, `issueDetailOut`, `projectOut`, `labelOut`, `commentOut`, `linkOut`), converted from store types, so a field added to a store struct does not silently change the CLI's contract. Text uses `text/tabwriter`: a list is one row per issue (`ID  PRI  STATUS  TITLE  DETAILS`, details holding due, waiting on, owed to, project, labels and `3/9` sub-issue progress); `show` is a label-value block followed by sections for sub-issues, links and comments. Times print in local time in text and UTC in JSON.

**Standard input for long text.** `--notes -` and `comment <id> -` read all of stdin. That covers multi-line notes without an editor integration.

**Command log.** `Execute` logs `msg="command"` with `command` (the cobra path, such as `project add`), `exit_code` and `duration_ms` at `info`, through the logger on the context. Arguments and flag values are never logged; the `add-log` rule against content applies here too.

**Tests drive `Execute`.** A helper sets `TODOS_DB` to a temporary path, runs `Execute` with args and buffers, and returns stdout, stderr and the exit code. Assertions read JSON output where they check data and text output where they check layout. The store tests remain the place for rules; CLI tests cover parsing, mapping to store calls, output and exit codes.

## Risks / Trade-offs

- [JSON shape drifts from what MCP later returns] → Both are new; `add-mcp-server` can reuse `output.go`'s types by moving them to a shared package.
- [Project names that look like numbers] → A project named `2026` is reached by its id only. Rare enough to accept; the error for a missing id makes it visible.
- [cobra adds a dependency] → It is small, widely used and only pulls in `pflag`; the alternative is maintaining help and flag parsing ourselves.
- [`--version` single dash stops working] → Nothing scripts it yet.

## Migration Plan

No data change. Builds after this change accept `--version` only.
