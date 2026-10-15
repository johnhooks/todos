## Context

Every write in `internal/store` goes through `Store.write(ctx, op, fn)`, which runs `fn(tx, now)` in one transaction and commits only when `fn` reports a change. Updates already load the old row (`issueRow`, `projectRow`), build the new one and compare them. Delete, restore and purge (from `add-delete`) work on a subtree of ids collected by `subtree`. Migrations run one per transaction with foreign keys on. Every table uses `INTEGER PRIMARY KEY` without `AUTOINCREMENT`, so SQLite hands a purged newest id to the next insert. Requirements are in `specs/history/spec.md`.

## Goals / Non-Goals

**Goals:**
- History recorded by the same transaction as the write, so neither exists without the other.
- The changes of one write grouped, so a later undo can reverse a whole write.
- Ids that mean the same record forever, so old history never names a newcomer.
- Recording that a new write path cannot easily skip, and field lists that cannot silently fall behind the schema.

**Non-Goals:**
- Undo itself. Grouped old values make it possible later; nothing here applies them.
- Diagnostic logging; that is `add-log`.

## Decisions

**A changeset per write, a change per record.** Migration `0003_history.sql` adds:

```sql
CREATE TABLE changesets (
  id     INTEGER PRIMARY KEY AUTOINCREMENT,
  at     TEXT NOT NULL,
  op     TEXT NOT NULL,
  via    TEXT,
  reason TEXT
);
CREATE INDEX changesets_at ON changesets(at);

CREATE TABLE changes (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  changeset_id INTEGER NOT NULL REFERENCES changesets(id),
  kind         TEXT NOT NULL,
  issue_id     INTEGER,
  project_id   INTEGER, -- set only on project changes
  comment_id   INTEGER,
  fields       TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX changes_changeset ON changes(changeset_id);
CREATE INDEX changes_issue     ON changes(issue_id);
CREATE INDEX changes_project   ON changes(project_id);
```

A single `events` table with a write id column was the lighter alternative; the table was chosen so time, operation, entry point and reason are stored once per write and a group has a row of its own that no purge of a single change can orphan. A parent-event id was rejected for the same reason. `changes` has no foreign keys to issues, projects or comments: a project purge records changes naming the purged project, and purges erase changes in their own order. No `CHECK` on `kind` or `op`; they are Go constants, and a new one would otherwise mean rebuilding the table.

**`Store.write` opens the changeset.** It validates via and reason (one line, trimmed; an `invalid` error on field `via` or `reason`), then inserts the changeset row inside the transaction before running `fn`. A rejected or unchanged write rolls back, taking the row with it. `record(ctx, tx, change{...})` inserts a change into `(SELECT MAX(id) FROM changesets)`: writes are serialized by the immediate transaction lock, so the newest changeset inside the transaction is always the current write's, and no closure needs a changeset id passed in.

**Fields as old/new pairs.** `fields` is a JSON object from field name to `[old, new]`, with empty values as `null`: `{"status": ["open", "done"], "closed_at": [null, "2026-10-14T15:02:11Z"]}`. A created record has `null` for every old value; labels and links use the same shape (`{"label": [null, "review"]}`). Priority is recorded by name. `issueRow.fields()` and `projectRow.fields()` return `map[string]any` keyed by column name and `diffFields` compares two of them; a test compares each map's keys with the table's columns (`PRAGMA table_info`) minus `id`, `created_at`, `updated_at`, `deleted_at` and `deleted_with`.

**Which records get changes.**
- Delete and restore record one change per issue whose mark changed; the ids are collected before the `UPDATE`.
- A project purge records `issue_updated` for every issue that held the project, deleted ones included, before clearing `project_id`.
- The `updated_at` touch from comments, labels and links is not a change of its own.

**Purge erases, then prunes.** Issue purge deletes `changes WHERE issue_id IN (subtree)`, which covers their comment, label and link changes. Comment purge deletes `WHERE comment_id = ?`. Project purge deletes `WHERE project_id = ?`; only project changes set it, so the issues' changes stay. Each purge then deletes changesets with no changes left (`NOT EXISTS`, using `changes_changeset`), which removes emptied ones and the purge's own when it recorded nothing.

**Ids never reused.** `AUTOINCREMENT` on `changesets` and `changes`, and `0003_history.sql` rebuilds `projects`, `issues` and `comments` with it, following SQLite's procedure for schema changes that `ALTER TABLE` cannot make: create the new table, copy every row with its id, drop the old, rename, recreate indexes. Copying the ids sets `sqlite_sequence`, so the next id continues past the largest. `links`, `labels` and `issue_labels` are not rebuilt: history records a link's ref and URL and a label's name, never their ids.

**The migration runner turns foreign keys off around each step.** Dropping a table that others reference fails with foreign keys on, and `PRAGMA foreign_keys` cannot change inside a transaction. `migrate` therefore takes one connection (`db.Conn`), sets `foreign_keys = OFF`, runs the migration in a transaction, runs `PRAGMA foreign_key_check` and rolls back if it reports anything, sets `user_version`, commits, and turns foreign keys back on before returning the connection to the pool.

**Reading.** `History(ctx, HistoryFilter{IssueID, ProjectID, Since})` returns `[]Changeset` oldest first, each with `Changes []Change` holding only the matching changes. One query joins `changes` to `changesets`, filters on the change for an issue or project and on the changeset's time for `Since`, orders by change id, and groups rows by changeset. With `IssueID` or `ProjectID` it first checks the record exists, deleted or not. Types: `Changeset{ID, At, Op, Via, Reason, Changes}`, `Change{ID, Kind, IssueID, ProjectID, CommentID, Fields map[string]FieldDiff}`, `FieldDiff{Old, New any}`, with whole numbers decoded as `int64`.

**Entry point and reason ride on the context.** `store.WithVia(ctx, "cli")` and `store.WithReason(ctx, "superseded")`, rather than two optional parameters on about twenty methods.

## Risks / Trade-offs

- [A new write path forgets `record`] → The random-sequence test checks that every successful write leaves exactly one non-empty changeset and every rejected write leaves none.
- [The table rebuild loses data or references] → The migration test seeds a version 2 database with every table populated, upgrades it, and compares every row and `PRAGMA foreign_key_check`.
- [Notes are long and every edit stores them twice] → Negligible at one person's volume; a text diff can replace the pair later without changing the read API.

## Migration Plan

`0003_history.sql` creates the two history tables and rebuilds `projects`, `issues` and `comments` with `AUTOINCREMENT`, keeping every row and id. Existing records get no history, as the spec requires.
