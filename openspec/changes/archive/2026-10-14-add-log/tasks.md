## 1. Log file

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [x] 1.1 Add `logging.Open(dbPath)` returning a JSON logger with UTC time on `todos.log` beside the database (mode `0600`, directories created) and a closer; remove `FromEnv`, `New`'s text format and `TODOS_LOG_FORMAT`; verify the Default location, Database elsewhere and One entry scenarios and the file mode
- [x] 1.2 Parse `TODOS_LOG_LEVEL`; verify each level, mixed case, unset, and the Unknown level scenario
- [x] 1.3 Rotate at open when the file is over 10 MB, and fall back to stderr with one warning when the file cannot be opened; verify the Large log scenario (an existing `.1` is replaced) and the Unwritable directory scenario

## 2. Store

- [x] 2.1 Keep the context's logger on `Store` at `Open`; log `open` with the path and `upgrade` with `from` and `to` per migration; verify the Upgrade scenario
- [x] 2.2 Log every write in `Store.write` with `op`, attrs, `outcome` and `duration_ms`, at `info` or at `error` for internal errors; verify the Successful write, Rejected write and Internal failure scenarios, the last asserting exactly one `error` line
- [x] 2.3 Add `logRead` and defer it from `GetIssue`, `ListIssues`, `GetProject`, `ListProjects`, `ListDeletedProjects` and `ListLabels`; verify the Debug enabled scenario and that an `info` logger writes nothing for a successful read
- [x] 2.4 Remove the label attr from `AddLabel` and `RemoveLabel`; verify the Title kept out scenario with a test that runs every write and read with distinctive values and finds none of them in the log

## 3. Wiring and wrap up

- [x] 3.1 Open the log in `cmd/todos` before anything else, put the logger on the context and close it on exit; verify `TODOS_DB=<tmp>/todos.db go run ./cmd/todos -version` prints the version and creates `<tmp>/todos.log`
- [x] 3.2 Replace the `add-app-log` row in `docs/roadmap.md` with `add-log` (structured log file beside the database; operations, outcomes and internal errors; no content)
- [x] 3.3 Run `go vet ./...` and `go test -race ./...`; verify both pass
