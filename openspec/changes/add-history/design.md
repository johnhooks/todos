## Context

Every write in `internal/store` goes through `Store.write(ctx, op, fn)`, which runs `fn(tx, now)` in one transaction. Updates already load the old row (`issueRow`, `projectRow`), build the new one and compare them to decide whether anything changed. Delete, restore and purge (from `add-delete`) work on a subtree of ids collected by `subtree`. `internal/logging` already builds a `slog` logger on stderr; nothing calls it yet. Requirements are in `specs/history/spec.md`.

## Goals / Non-Goals

**Goals:**
- History recorded by the same transaction as the change, so neither exists without the other.
- Recording that a new write path cannot easily skip, and a field list that cannot silently fall behind the schema.

**Non-Goals:**
- Undo. The old values make it possible later; nothing here applies them.
- Diagnostic logging. That is `add-app-log`, which only wires `internal/logging` into the interfaces.

## Decisions

**One `events` table, no foreign keys.** Migration `0003_history.sql`:

```sql
CREATE TABLE events (
  id         INTEGER PRIMARY KEY,
  at         TEXT NOT NULL,
  kind       TEXT NOT NULL,
  issue_id   INTEGER,
  project_id INTEGER,   -- set only on project events
  comment_id INTEGER,
  via        TEXT,
  reason     TEXT,
  changes    TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX events_issue   ON events(issue_id);
CREATE INDEX events_project ON events(project_id);
CREATE INDEX events_at      ON events(at);
```

No foreign keys: an `issue_updated` event written by a project purge names a project that no longer exists, and purge erases events explicitly in its own order. No `CHECK` on `kind`, because adding a kind would mean rebuilding the table; kinds are Go constants. `id` order is insertion order, which is time order, and reads sort by it.

**Changes as old/new pairs.** `changes` is a JSON object from field name to `[old, new]`, with empty values as `null`: `{"status": ["open", "done"], "closed_at": [null, "2026-10-14T15:02:11Z"]}`. A created record has `null` for every old value. Labels and links use the same shape (`{"label": [null, "review"]}`), so a reader handles one form. Priority is recorded by name, not its stored number.

**Field lists are explicit, guarded by a test.** `issueRow.fields()` and `projectRow.fields()` return `map[string]any` keyed by column name; `diffFields(old, new)` compares two maps. Reflection over struct tags was the alternative; explicit maps are easier to read and let priority map to its name. A test compares each map's keys with the table's columns (`PRAGMA table_info`) minus `id`, `created_at`, `updated_at`, `deleted_at` and `deleted_with`, so a column added later without a field fails the build's tests.

**Entry point and reason ride on the context.** `store.WithVia(ctx, "cli")` and `store.WithReason(ctx, "superseded")`. Adding parameters to every write method was the alternative; it touches about twenty signatures for two optional values, and every interface already builds a context per request. `Store.write` validates the reason (one line, trimmed) before running `fn`, so a bad reason rejects the write with an `invalid` error on field `reason`.

**Recording is a call inside the write.** `record(ctx, tx, now, event{Kind, IssueID, CommentID, ProjectID, Changes})` inserts one row, reading via and reason from `ctx`. Each write closure calls it after its own statements, in the same `tx`. Changing `write`'s callback to return events was considered; it would rewrite every closure to gain nothing, since both forms commit together.

**Which rows get events.**
- Delete and restore record one event per issue whose mark changed, so the ids are collected before the `UPDATE` (`deleted_at IS NULL` for delete, `deleted_with = ?` for restore).
- A project purge records `issue_updated` for every issue that held the project, deleted ones included, before clearing `project_id`.
- The touch of `updated_at` that comments, labels and links do is not an event of its own; the comment, label or link event is.

**Purge erases in the same transaction.** Issue purge adds `DELETE FROM events WHERE issue_id IN (subtree)`, which takes the issues' comment, label and link events too because those carry `issue_id`. Comment purge deletes `WHERE comment_id = ?`. Project purge deletes `WHERE project_id = ?`; only project events set `project_id`, so its issues' events stay.

**Reading.** `History(ctx, HistoryFilter{IssueID, ProjectID, Since})` returns `[]Event`, oldest first. With `IssueID` or `ProjectID` it checks the record exists, deleted or not, and fails with not-found otherwise. `Event.Changes` is `map[string]Change` with `Old` and `New` as `any` decoded from JSON.

**Roadmap.** The decision "Every change is logged with who made it and why, in a log file, not the database" becomes: changes are recorded as history in the database with the entry point and an optional reason; diagnostics go to stderr. `add-change-log` is replaced by `add-history` (this change) and a planned `add-app-log` row: `TODOS_LOG_LEVEL`, and each interface logging an internal error once, with its attrs, where it turns the error into a response.

## Risks / Trade-offs

- [A new write path forgets `record`] → The random-sequence test gains a check that every successful write adds at least one event and every rejected one adds none.
- [Notes are long and every edit stores them twice] → Negligible at one person's volume; a text diff can replace the pair later without changing the read API.
- [Events grow without bound] → Same scale argument; purge already removes them with their records.

## Migration Plan

`0003_history.sql` only creates a table and indexes; existing data is untouched and has no events, as the spec requires.
