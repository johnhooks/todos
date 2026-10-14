## 1. Module

- [x] 1.1 Create `go.mod` (module `todos`, Go 1.27), `cmd/todos/main.go` that prints its version for `todos --version`, and a `Makefile` with `build` (`CGO_ENABLED=0`, `-trimpath`) and `test`; verify `make build` produces `./todos` and `./todos --version` prints a version
- [x] 1.2 Add `modernc.org/sqlite`; verify `go mod tidy` and `CGO_ENABLED=0 go build ./...` succeed
- [x] 1.3 Add `internal/logging` (`New` with text or JSON handler on stderr chosen by `TODOS_LOG_FORMAT`, `ContextWithLogger`, `LoggerFromContext` falling back to `slog.Default()`); verify a table-driven test that each format writes the expected shape to a buffer and that a bare context returns the default logger
- [x] 1.4 Add `internal/errs` (`Error` with code, safe message, field, attrs and cause; `New`, `Wrap`, `Field`, `Unexpected`; `Is` by code; `Public`; `LogValue`); verify a table-driven test that `errors.Is` matches by code through a `fmt.Errorf` wrap, `Public` returns the safe message for safe errors and `internal` with "Something went wrong." for unsafe and foreign errors, and a JSON slog handler records the code, attrs and cause text

## 2. Opening and migrations

- [x] 2.1 Resolve the database path (`TODOS_DB`, else `~/.local/share/todos/todos.db`), creating missing directories; verify with tests for the default and overridden paths using `t.TempDir()`
- [x] 2.2 Open with WAL, `foreign_keys=ON` and a 5 second busy timeout in the DSN; verify a test reads `journal_mode` as `wal` and `foreign_keys` as `1` on a pooled connection
- [x] 2.3 Add embedded `migrations/0001_initial.sql` (every table in design.md) and the runner using `PRAGMA user_version`, one transaction per file; verify a new file reaches the latest version and a second open is a no-op
- [x] 2.4 Refuse a database above the latest migration; verify the error names both versions and the file's bytes are unchanged
- [x] 2.5 Verify an upgrade: a test builds a version 1 database with an issue, applies a throwaway version 2 migration from the test's migration set, and finds the issue intact
- [x] 2.6 Return validation, not-found and conflict failures as safe `errs` errors and every database failure as `errs.Unexpected` with the operation and ids; verify a table-driven test across operations that each failure has the expected code and that no internal error's `Public` message contains SQL or a path
- [x] 2.7 Route every write through one helper that runs validate, diff, write, commit in a transaction and skips the write when the diff is empty; verify a test that an unchanged update leaves `updated_at` as it was

## 3. Issues

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.


- [x] 3.1 Define the issue type, statuses, priority names to integers, and the injectable clock; verify a test with a non-UTC fixed clock stores UTC timestamps
- [x] 3.2 Implement add: trimmed single-line title, defaults (`open`, no priority), optional fields; verify tests for the minimal issue, empty title, multi-line title and source scenarios
- [x] 3.3 Implement status rules for add and update: unknown status rejected, waiting needs a name, leaving waiting clears it, closing sets `closed_at` and clears snooze, reopening clears `closed_at`, done to dropped keeps it; verify one test per scenario
- [x] 3.4 Implement priority (set, clear, unknown rejected), `owed_to` (set, clear, kept on close, independent of waiting), and validation of due and snooze dates; verify one test per scenario in Priority, Owed to someone and Dates
- [x] 3.5 Implement snoozing: allowed only on open or waiting issues; verify the snoozing-a-closed-issue scenario
- [x] 3.6 Implement parents: missing parent, own parent and cycles rejected with a recursive check inside the transaction; clearing makes the issue top level; no status cascade; verify one test per sub-issue scenario
- [x] 3.7 Implement update with pointer-field patches, `updated_at` bump, and not-found; verify the partial update and missing issue scenarios
- [x] 3.8 Implement comments: non-empty body, stored with time, bumps `updated_at`, leaves notes alone; verify both comment scenarios

## 4. Projects

- [x] 4.1 Implement create and update: trimmed name unique ignoring case, optional description and target date, statuses with `closed_at` rules, no-op updates write nothing; verify each scenario in Creating a project, Project statuses and Updating a project
- [x] 4.2 Implement issue membership: project must exist, set and clear, a new sub-issue inherits its parent's project unless one (or none) is given, no cascade either way; verify each scenario in Issues in a project
- [x] 4.3 Implement get with open and closed issue counts, and list by status ordered by target date then name; verify the default list scenario and the counts

## 5. Labels

- [x] 5.1 Implement adding a label to an issue (created on first use, first spelling kept, no-op if present) and removing one (label kept); verify each scenario in Label names and Labelling issues, including that adding a label twice leaves `updated_at` unchanged
- [x] 5.2 Implement listing labels with open and waiting counts; verify the counts scenario

## 6. Links

- [x] 6.1 Implement `internal/links` parsing for every row of the spec's table; verify a table-driven test covering each kind, upper-case GitHub owners, Linear slugs, Slack `thread_ts`, `~/` and `file://` paths, URL fragments, and rejected input
- [x] 6.2 Implement adding and removing a link on an issue, rejecting a ref already on that issue and allowing it on others, with cached columns empty; verify each scenario in Links on an issue and Cached link state

## 7. Reading issues

- [x] 7.1 Implement get issue with parent, project, direct sub-issues, labels, links and comments, and not-found; verify a test that builds an issue with each attached and reads them all back
- [x] 7.2 Implement list filters: statuses, text (with `%`, `_` and the escape character escaped), due on or before, parent or top level only, project, all-of labels, person against waiting on and owed to ignoring case, priorities, link ref, closed on or after, and snoozed included or not against the local date; verify one test per filter, a combination, a search for `50%` matching only literal text, and the default list, done today, person, already tracked and snooze scenarios
- [x] 7.3 Implement row extras (parent id, project, labels, sub-issue total and closed counts) and ordering by priority with none last, then due date with undated last, then oldest first; verify the sub-issue progress and ordering scenarios

## 8. Wrap up

- [x] 8.1 Run `go vet ./...` and `go test -race ./...`; verify both pass and `go.mod` lists only `modernc.org/sqlite` as a direct dependency
- [x] 8.2 Add a short `README.md` (what it is, `make build`, `make test`, `TODOS_DB`) and update `add-todo-store` in `docs/roadmap.md`; verify no real names, tickets or PRs appear in committed files
