## Why

Agents read the CLI's errors as much as people do, and several errors break the contract the cli spec sets:
- A bad flag placed before `--json` prints text instead of JSON, and agents usually append `--json` last.
- A command that fails on several ids prints several JSON objects.
- Some messages show Go internals.
- Help writes to the log and creates directories.
- `help` for an unknown command exits 0.
- `relate` takes a repeated kind flag without complaint.
- `project show` counts snoozed issues but leaves them out of its list.

Each is small. Together they decide whether a caller can trust the exit code and the JSON.

## What Changes

- `--json` anywhere on the command line makes every error JSON. That includes a flag error found before `--json` is reached.
- With `--json`, a command that reports several failures prints one error object. Its `error` describes the first failure, and `errors` lists every failure with the id, label or link it concerns. A bad `--reason` is reported once, not once per id.
- Help, `help <command>` and `--version` write no log entry, and create no directory, log file or database. The log file is created when the first entry is written.
- `todos help <unknown>` and `todos <unknown> --help` are usage errors that exit 2, as `todos <unknown>` already is.
- Error messages name the flag or argument the user typed and state the rule in plain words. They never show parser internals such as `strconv.ParseInt`, Go struct field names, `EOF`, or a view key the user did not type. For example, `--per-page` says `--per-page must be a whole number`, and `--view ''` says the view is empty.
- `relate`'s help says which way each kind flag points. Giving a kind flag twice is a usage error. An id of 0 or below in a kind flag is a usage error that exits 2, as it is for every positional id.
- `project show` lists the project's snoozed open and waiting issues, marked as snoozed, so the list matches the count above it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `cli`: Database and entry point (help creates nothing), Projects (`project show` lists snoozed issues), JSON output (`--json` anywhere, one error object for several failures), Errors and exit codes (messages, unknown help topics), Command log (help and `--version` are not logged).
- `issue-relations`: Command line (a repeated kind flag and a non-positive id are usage errors).
- `logging`: Log file location (created on the first entry).

## Impact

- `internal/cli`: argument pre-scan for `--json`, error reporting and the multi-failure shape, flag error rewriting, `relate` flags and help, `project show` filters, and help handling.
- `internal/logging`: the file opened on the first write instead of at start.
- `cmd/todos/main.go`: no change to the order of work, since the logger no longer touches the disk until it writes.
- The CLI fuzz test's skip for flag errors before `--json` is removed.
- No store, schema or dependency changes.
