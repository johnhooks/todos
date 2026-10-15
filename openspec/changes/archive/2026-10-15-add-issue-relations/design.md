## Context

Issues relate only through `parent_id`. Every write goes through `Store.write`, which opens a changeset; `record` adds a change with `issue_id`, `project_id` and `comment_id` columns and a `fields` JSON object of `[old, new]` pairs. Purges delete changes by `issue_id` and prune empty changesets. Soft delete marks issues with `deleted_at` and `deleted_with`, and reads hide deleted records. `internal/cli` (from `add-cli-issues`) builds cobra commands on an `app` with shared output types in `output.go`. Requirements are in `specs/issue-relations/spec.md` and the `history` delta.

## Goals / Non-Goals

**Goals:**
- One row per relation, readable from either side, so no write has to keep two rows in step.
- "Blocked" computed at read time, so closing or deleting a blocker needs no write to the issues it blocked.

**Non-Goals:**
- Showing a chain of blockers transitively; only direct blockers are listed.
- Relations to projects, comments or links.

## Decisions

**One table, one row per relation.** Migration `0005_relations.sql`:

```sql
CREATE TABLE issue_relations (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  issue_id   INTEGER NOT NULL REFERENCES issues(id),
  related_id INTEGER NOT NULL REFERENCES issues(id),
  kind       TEXT NOT NULL CHECK (kind IN ('blocks','related','duplicate')),
  created_at TEXT NOT NULL,
  CHECK (issue_id != related_id)
);
CREATE UNIQUE INDEX issue_relations_pair
  ON issue_relations(MIN(issue_id, related_id), MAX(issue_id, related_id));
CREATE INDEX issue_relations_related ON issue_relations(related_id);
```

`issue_id` is the side the kind is read from: it blocks, or it is the duplicate. `related` is stored with the lower id in `issue_id` so a pair has one spelling. The expression index enforces "at most one relation per pair" in the database as well as in the store's check, which gives the friendly error. Storing both directions as two rows was the alternative; it doubles every write and lets the halves disagree.

**Store API.** `AddRelation(ctx, issueID int64, kind RelationKind, otherID int64) error` with `RelationKind` `blocks`, `blocked_by`, `related`, `duplicate_of`; `blocked_by` is stored as `blocks` with the ends swapped. `RemoveRelation(ctx, a, b int64) error` removes whatever relation the pair has. Both run in `Store.write` with op `add_relation` and `remove_relation`, check both issues with `liveIssue`, touch both issues' `updated_at`, and record `relation_added` or `relation_removed` on each end.

**Loop check.** Before adding `a blocks b`, a recursive CTE walks `blocks` edges from `b`, live issues only, and rejects if it reaches `a`. Deleted issues are skipped because their relations are hidden; restoring one could close a loop, which is accepted rather than refusing the restore, and the walk is depth-limited the way the sub-issue ancestor check is.

**Duplicates.** Inside the same write as the relation: reject if the duplicate already has a `duplicate` row as `issue_id`, if the original has one as `issue_id` (naming its original), or if the duplicate has any row as `related_id` of kind `duplicate`. Then, if the duplicate is open or waiting, apply the status change through the same path `UpdateIssue` uses (`applyIssueRules` and an `issue_updated` change), so closed time and snooze clearing behave exactly as a manual drop.

**History gets `related_id`.** Migration 0005 adds `changes.related_id INTEGER` with an index. A relation change sets `issue_id` to the end it concerns and `related_id` to the other end, and `fields` holds `{"relation": [null, "blocked_by"]}` from that end's view. `Change` gains `RelatedID`. Purge then erases `WHERE issue_id IN (...) OR related_id IN (...)` with no JSON parsing, which is what makes "every change naming a purged issue" cheap and exact. The invariant test's "no change names a missing issue" check includes `related_id`.

**Purge removes relations silently.** `PurgeIssue` deletes relation rows with either end in the purged tree, before the issues. It records nothing on the surviving issue: any change it recorded would name the purged id, which the same purge must erase. A project purge records `issue_updated` because the survivor's own field changed; here only a separate record disappears.

**Reads.** `Issue` gains `BlockedBy []int64`, filled for listed issues by one extra query over the listed ids (live blockers that are open or waiting), the way labels are filled today. The issue view (see `list-query`) gains a `blocked` field taking `is` true or false, an `EXISTS` clause with the same condition or its negation; it is one entry in the field table. `IssueDetail` gains `Relations []Relation{Kind, IssueID, Title, Status}` in the five side-relative kinds, joined to live issues only, ordered by kind then id.

**Deleted issues keep their rows.** Delete and restore do not touch `issue_relations`; every read joins to live issues. That makes restore bring relations back for free, matching how sub-issues behave.

**CLI.** `relate` takes the issue as its argument and exactly one of `--blocks`, `--blocked-by`, `--related`, `--duplicate-of`; none or several is a usage error. It prints both issues as rows (an array in JSON). `unrelate` takes two ids. `list --blocked` adds the filter `blocked is true`; the list's details gain `blocked by 4 9`, ids separated by spaces as labels are, since the details themselves are separated by commas. `show` gains a Relations section of `KIND  ID  STATUS  TITLE` rows. JSON adds `blocked_by` to `issueOut` (omitted when empty) and `relations` to `issueDetailOut`.

**Roadmap.** The `add-issue-relations` row in phase 2, after `add-list-query`, is marked done when the change is archived.

## Risks / Trade-offs

- [Restoring an issue can complete a `blocks` loop] → Accepted; a loop only means two issues each show the other as a blocker, and removing one relation fixes it. Refusing a restore over it would be more surprising.
- [`BlockedBy` adds a query to every list] → One indexed query over the listed ids; lists are small.
- [Expression index needs SQLite 3.9 or later] → The embedded SQLite is 3.53.

## Migration Plan

Migration 0005 creates the table and adds the column; existing data needs nothing. Earlier binaries refuse the upgraded database through the existing version check.
