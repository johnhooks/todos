## Context

`internal/logging` has `New(w, format)`, `FromEnv()` (stderr, `TODOS_LOG_FORMAT`) and helpers that carry a `*slog.Logger` on a context; nothing calls them. `internal/store` builds `*errs.Error` values whose `Attrs` and `LogValue` hold the detail for logs, and every write passes through `Store.write(ctx, op, fn, attrs...)`. Reads are separate public methods (`GetIssue`, `ListIssues`, `GetProject`, `ListProjects`, `ListDeletedProjects`, `ListLabels`). `cmd/todos` has no commands yet. Requirements are in `specs/logging/spec.md`.

## Goals / Non-Goals

**Goals:**
- One file that every process appends to, readable with `jq`.
- Logging in the two places every operation passes through, so later layers get it without doing anything.

**Non-Goals:**
- Per-command or per-tool lines from the CLI, MCP or web layers; each adds those when it is built, through the same logger.
- Recording what changed; that is history.

## Decisions

**The file sits next to the database.** `logging.Open(dbPath)` returns a `*slog.Logger` and an `io.Closer` for `filepath.Join(filepath.Dir(dbPath), "todos.log")`, opened `O_APPEND|O_CREATE|O_WRONLY` with mode `0600`. Deriving it from the database path means `TODOS_DB` in a test isolates the log too, with no second variable. XDG's state directory is the conventional home for logs; keeping the log beside the database was chosen so both are found, backed up and removed together.

**JSON lines, always, with UTC time.** `slog.NewJSONHandler` with a `ReplaceAttr` that writes `time` in UTC. `TODOS_LOG_FORMAT` and `FromEnv` are removed: a file read by `jq` and by Claude has no use for the text format, and nothing uses either today.

**The store owns its logger.** `Open` takes the logger from the context (`logging.LoggerFromContext`) and keeps it on `Store`, so reads and writes log through `s.log` with no logger argument. A store opened without one logs to `slog.Default()`; the store tests open theirs with a discard logger, and the log tests with a buffer.

**Writes log in `Store.write`.** After the transaction it logs `msg="write"` with `op`, the attrs passed in, `outcome` and `duration_ms`. Outcome is `changed`, `unchanged`, or the error's code. `invalid`, `not_found` and `conflict` log at `info`; `internal` logs at `error` with the error itself as an attr, so `errs.Error.LogValue` supplies cause and detail. Logging there, and nowhere else in the store, is what makes an internal error appear once.

**Reads log through one helper.** Each public read ends with `defer s.logRead(ctx, op, start, &err, attrs...)`: `debug` on success, `error` on an internal error, `debug` for any other error. `History`, added by `add-history`, is logged the same way. `GetIssue` and the project writes call private `listIssues` and `project`, so one call logs one line. Wrapping reads in a closure like `write` was the alternative; a deferred call changes no read's structure.

**Attrs carry ids only.** The store's attrs today include `slog.String("label", name)` in `AddLabel` and `RemoveLabel`; those are removed. A create passes its new id as a `slog.LogValuer` that reads the id after the insert, since it is unknown when the attrs are built. A rejected write logs its code and field but not its message, which can quote a value (a duplicate link names its ref). A test writes one of every operation with distinctive values (title, notes, comment, person, label, URL, project name) and asserts none appears in the log. Internal error causes are driver messages, which name tables and constraints, not values.

**Level from `TODOS_LOG_LEVEL`.** Parsed case-insensitively with `slog.Level.UnmarshalText`; an unknown value falls back to `info` and logs one warning naming it.

**Rotation once, at open.** If `todos.log` is over 10 MB when `logging.Open` runs, it is renamed to `todos.log.1`, replacing the old one. Checking at open rather than on every write keeps writes to a single append, and one generation is enough history for debugging.

**Failure falls back to stderr.** If the directory or file cannot be opened, `logging.Open` returns a stderr JSON logger and logs one `warn` entry with the reason. It never returns an error that stops the application.

**Startup entries.** `Open` logs `msg="open"` with the database path, and `migrate` logs `msg="upgrade"` with `from` and `to` for each migration applied.

**Roadmap.** The planned `add-app-log` row becomes `add-log`, described as a structured log file next to the database.

## Risks / Trade-offs

- [Two processes write at once] → Each entry is one `write` on an `O_APPEND` file, which local filesystems apply whole; lines do not interleave at the sizes logged here.
- [Two processes start at once with a large log] → Both may try to rotate; the second rename can replace `todos.log.1` with a nearly empty file. The window is a few microseconds on a personal machine; losing an old log generation is acceptable.
- [A later attr leaks content] → The no-content test covers every write and read, so a new operation added to it with a content attr fails.

## Migration Plan

No schema change. Existing installs start a log file on their next run.
