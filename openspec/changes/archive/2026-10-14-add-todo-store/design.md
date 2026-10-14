## Context

The repo has no code yet. The store is the bottom layer of `docs/roadmap.md`: the CLI, the MCP server and the web page all call it in later changes, and those may run as separate processes against the same file at the same time (a terminal command while a Claude session's `todos mcp` is running, for example). Requirements are in the four spec files under `specs/`.

The module requires Go 1.27 (`toolchain go1.27.2` in `go.mod`); an older installed `go` downloads that toolchain automatically. Current `modernc.org/sqlite` releases need Go 1.26 or later.

## Goals / Non-Goals

**Goals:**
- One Go package that owns the schema and every rule in the specs, so later layers cannot bypass them.
- The whole data model settled now, so later changes add behaviour, not tables.
- Safe concurrent use of one database file by several processes.

**Non-Goals:**
- A public Go API for other modules; the package is `internal`.
- Full-text search. A substring match is enough for one person's list.
- History of changes. There is no activity table; who changed what and why is recorded in a log file by `add-change-log`, the next change. "Done today" is answered by `closed_at`, and comments are their own table because they are content.

## Decisions

**Layout.** `cmd/todos/main.go` for the binary; `internal/store/` for the store; `internal/store/migrations/*.sql` embedded with `embed`; `internal/links/` for URL parsing, which has no database dependency and is tested on its own. The module path is `todos`; it can be renamed when the repo gets a remote.

**Driver: `modernc.org/sqlite`.** It is pure Go, so `CGO_ENABLED=0 go build` produces one static binary. `mattn/go-sqlite3` is faster but needs cgo, and speed does not matter at this size.

**Connection settings.** Each open sets WAL mode, `foreign_keys=ON` and a 5 second `busy_timeout` through the DSN, so they apply to every pooled connection, plus `_txlock=immediate` so a transaction that reads before it writes waits for the lock instead of failing to upgrade it. A newer-version check runs on a read-only connection first, because switching to WAL modifies the file. WAL lets a reader and a writer in different processes proceed together; the busy timeout makes a second writer wait instead of failing with `SQLITE_BUSY`.

**Migrations: numbered SQL files and `PRAGMA user_version`.** Each file runs in its own transaction and sets `user_version` to its number. A database above the highest number is refused. A migration library was rejected: it adds a dependency and a table for a loop over a few files.

**Schema** (`0001_initial.sql`).

```sql
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL UNIQUE COLLATE NOCASE,
  description TEXT NOT NULL DEFAULT '',
  status      TEXT NOT NULL DEFAULT 'active'
              CHECK (status IN ('active','paused','done','dropped')),
  target_on   TEXT,                       -- YYYY-MM-DD
  created_at  TEXT NOT NULL,
  updated_at  TEXT NOT NULL,
  closed_at   TEXT
);

CREATE TABLE issues (
  id            INTEGER PRIMARY KEY,
  parent_id     INTEGER REFERENCES issues(id),
  project_id    INTEGER REFERENCES projects(id),
  title         TEXT NOT NULL,
  notes         TEXT NOT NULL DEFAULT '',
  status        TEXT NOT NULL DEFAULT 'open'
                CHECK (status IN ('open','waiting','done','dropped')),
  priority      INTEGER NOT NULL DEFAULT 0
                CHECK (priority BETWEEN 0 AND 4),  -- 0 none, 1 urgent .. 4 low
  waiting_on    TEXT,
  owed_to       TEXT,
  due_on        TEXT,                     -- YYYY-MM-DD
  snoozed_until TEXT,                     -- YYYY-MM-DD, local date
  source        TEXT NOT NULL DEFAULT '',
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL,
  closed_at     TEXT
);
CREATE INDEX issues_status  ON issues(status);
CREATE INDEX issues_parent  ON issues(parent_id);
CREATE INDEX issues_project ON issues(project_id);

CREATE TABLE labels (
  id   INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE
);
CREATE TABLE issue_labels (
  issue_id INTEGER NOT NULL REFERENCES issues(id),
  label_id INTEGER NOT NULL REFERENCES labels(id),
  PRIMARY KEY (issue_id, label_id)
);

CREATE TABLE links (
  id         INTEGER PRIMARY KEY,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  kind       TEXT NOT NULL CHECK (kind IN
             ('github_pr','github_issue','linear_issue','slack_thread','file','url')),
  ref        TEXT NOT NULL,
  url        TEXT NOT NULL,
  title      TEXT,
  state      TEXT,
  detail     TEXT,                        -- JSON
  checked_at TEXT,
  created_at TEXT NOT NULL,
  UNIQUE (issue_id, ref)
);
CREATE INDEX links_ref ON links(ref);

CREATE TABLE comments (
  id         INTEGER PRIMARY KEY,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  body       TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX comments_issue ON comments(issue_id);
```

Timestamps are RFC 3339 UTC text at second precision, and dates are `YYYY-MM-DD` text, so both sort correctly as strings and read clearly in the `sqlite3` shell. `CHECK`s back up the Go validation for fixed sets; rules that depend on the previous state live in Go.

**Priority is an integer, 0 for none and 1 to 4 for urgent to low.** That is Linear's encoding. Sorting puts 0 last with `ORDER BY priority = 0, priority`. The store converts names to numbers at its edge; nothing outside it sees the integers.

**People are free text.** `waiting_on` and `owed_to` are trimmed strings, compared with `COLLATE NOCASE` when filtering. A `people` table would stop "QA" and "the QA team" splitting, but costs a lookup step on every capture. It can be added later by a migration that reads the distinct values.

**Snooze is a local calendar date.** "Hidden until Thursday" means Thursday on the machine's clock, not UTC, so the list compares `snoozed_until` with today's local date from the store's clock. Closing clears it, and snoozing a closed issue is rejected, so a stale snooze cannot hide a reopened issue.

**Sub-issues are a `parent_id` column.** An issue has at most one parent, so a nullable self-reference is the whole model. The cycle check walks up from the proposed parent with a recursive CTE inside the write transaction. Sub-issue counts come from a grouped subquery on `parent_id`, so a list needs no second query per row. A new sub-issue copies its parent's `project_id` when the caller names no project.

**Labels are created on first use** with `INSERT ... ON CONFLICT(name) DO NOTHING` followed by a lookup, so the first spelling wins. Unused labels stay; they cost nothing and keep their name.

**Link parsing is a pure function** in `internal/links`: input string to kind, ref and URL, with a table-driven test per row of the spec's table. The store calls it on add and relies on `UNIQUE (issue_id, ref)` for duplicates. `links_ref` serves the "already tracked?" lookup across issues.

**Rules live in one write path per table.** Add and update build the new row in Go, apply the rules, diff it against the old row, and write in one transaction. An empty diff writes nothing. Every write goes through one helper that runs validate, write, commit; that helper and the diff are where `add-change-log` will attach the log line and the reason, without touching each operation.

**Update input.** Patch structs with pointer fields: nil means unchanged; a pointer to the zero value clears an optional field (empty string for text and dates, 0 for `parent_id` and `project_id`, `none` for priority).

**Clock as a field.** The store holds `now func() time.Time`, defaulting to the system clock. Tests set fixed times, including a non-UTC zone, to check storage in UTC and snooze against the local date. There is no package-level state.

**Errors: safe for users, detailed for logs.** Adapted from the coded error type in another Go service in the workspace. `internal/errs` defines one type:

```go
type Error struct {
    Code  string      // not_found, invalid, conflict, internal
    Msg   string      // shown to a user; set only when Safe
    Safe  bool
    Field string      // for invalid input, the field at fault
    Attrs []slog.Attr // detail for logs: operation, ids, values
    Err   error       // the cause; never shown to a user
}
```

`New(code, msg)`, `Wrap(err, code, msg)` and `Field(field, msg)` make safe errors; `Unexpected(err, attrs...)` makes an unsafe internal one. (The match target for internal errors is `errs.Internal`, so the constructor cannot share the name.) `Is` matches by code, so callers write `errors.Is(err, errs.NotFound)` and never match message text. `Public(err)` returns the code and message an API, page or MCP tool may show: the safe message, or `internal` and "Something went wrong." for anything unsafe or not made by `errs`. `LogValue` gives slog the code, message, field, attrs and the whole cause chain, so a log line holds everything a user does not see. Plain wrapping still uses `fmt.Errorf("could not open database, %w", err)` beneath an `errs.Error`.

The store returns validation, not-found and conflict failures as safe errors with plain messages ("Title must be one line.", "Issue 999 does not exist.") and every database failure as `Unexpected` with the operation and ids attached. The store never logs; callers log the full error and show `Public(err)`. The source service's JSON detail tree and its de-duplication are left out, because nothing here sends errors over a network as data.

**Logging: `log/slog`, carried in the context.** `internal/logging` provides `ContextWithLogger` and `LoggerFromContext` (falling back to `slog.Default()`), and `New(format)` returning a text handler by default or JSON when `TODOS_LOG_FORMAT=json`. Loggers are scoped with `.With("issue", id)` and log key/value pairs. Output goes to stderr only, because stdout will carry the MCP protocol. This follows the shape of the zap setup in another Go service in the workspace with the standard library in place of zap, so the store keeps a single dependency.

**Tests are table-driven with the standard library.** Each behaviour with several cases is one `tests := []struct{ name string; ...; wantErr error }` table run with `t.Run(tt.name, ...)`, names reading as outcomes (`"error on empty title"`, `"trims whitespace"`). Errors are checked with `errors.Is(err, tt.wantErr)` against the `errs` codes rather than a boolean, so a case proves the kind of failure, not just that something failed. No assertion library.

**Text filter.** `LIKE` on title and notes, with `%`, `_` and the escape character in the user's text escaped.

**Tests use temp files, not `:memory:`.** With `database/sql`, each pooled connection to `:memory:` gets its own empty database. Each test sets `TODOS_DB` under `t.TempDir()`, which also exercises the real open path.

## Risks / Trade-offs

- [A long-running process holds a write lock and a CLI call times out] → Every write is one short transaction; the 5 second busy timeout covers realistic overlap.
- [Free-text people split into variants] → Case-insensitive matching covers the common case; a `people` table is a later migration.
- [`LIKE` is case-insensitive only for ASCII] → Acceptable for this list.
- [A bad migration on the real database] → Each migration runs in a transaction, and the database is one file that can be copied first.

## Open Questions

- Module path once a remote exists. Renaming is mechanical and changes no behaviour.
