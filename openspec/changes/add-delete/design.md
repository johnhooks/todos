## Context

`internal/store` has no delete path. Every table's foreign keys are plain `REFERENCES` with no `ON DELETE`, every write goes through `Store.write` (validate, diff, write, commit), and reads are built in `read.go` (`issueSelect`, `ListIssues`, `GetIssue`), `projects.go` (`projectColumns`, `ListProjects`) and `labels.go` (`ListLabels`). Requirements are in the three delta specs under `specs/`.

## Goals / Non-Goals

**Goals:**
- Deletion that is undoable by default and exact on restore, including for a subtree.
- One place per table that decides whether a row is deleted, so no read or write forgets the check.

**Non-Goals:**
- Automatic purge after a retention period.
- Deleting labels or links. Links already have remove; an unused label costs nothing.
- Recording who deleted what and why; that belongs to `add-change-log`.

## Decisions

**A nullable `deleted_at` column, not a status.** Deleted is orthogonal to status: a deleted `waiting` issue restores as `waiting` with its person and closed time untouched. Adding `deleted` to the status `CHECK` would lose the prior status or need a second column anyway. Migration `0002_soft_delete.sql`:

```sql
ALTER TABLE issues   ADD COLUMN deleted_at   TEXT;
ALTER TABLE issues   ADD COLUMN deleted_with INTEGER;  -- id of the issue whose delete marked this one
ALTER TABLE projects ADD COLUMN deleted_at   TEXT;
ALTER TABLE comments ADD COLUMN deleted_at   TEXT;
```

`deleted_at` alone is not enough to restore a subtree exactly: timestamps are second precision, so a sub-issue deleted on its own in the same second as its parent would be restored with it. `deleted_with` names the root of the delete that marked the row (the issue's own id when deleted directly). Restore clears every descendant with `deleted_with` equal to the restored issue's id. A sub-issue deleted earlier carries its own id and stays deleted.

**Subtree via recursive CTE.** Delete, restore and purge walk descendants with the same `WITH RECURSIVE` shape as the existing cycle check in `checkParent`, inside the write transaction.

**Purge order.** Inside one transaction: `DELETE` from `comments`, `links` and `issue_labels` where `issue_id` is in the subtree, then one `DELETE FROM issues WHERE id IN (subtree)`. SQLite checks immediate foreign keys at the end of each statement, so deleting parent and children in a single statement does not trip `parent_id`. No `ON DELETE CASCADE` is added; that would let a stray `DELETE` remove more than intended, and changing an existing foreign key in SQLite means rebuilding the table.

**Purging a project** sets `project_id = NULL` and `updated_at` on its issues, then deletes the project row. The issues' `updated_at` moves because their project changed.

**Writes reject deleted targets in one helper.** `loadIssueRow` and `loadProjectRow` gain the deleted column, and a `liveIssue(tx, id)` / `liveProject(tx, id)` check returns a safe `conflict` error ("Issue 4 is deleted.") when it is set. `UpdateIssue`, `AddComment`, `AddLabel`, `RemoveLabel`, `AddLink`, `RemoveLink`, `UpdateProject`, `checkParent` and `projectExists` call it. Removing a label or link from a deleted issue is rejected too, so a restore always gives back exactly what was deleted.

**Reads exclude deleted rows by default.**
- `issueSelect`'s sub-issue count subqueries, the project issue counts in `projectColumns`, and the `ListLabels` count add `deleted_at IS NULL`.
- `ListIssues` adds `i.deleted_at IS NULL`, or `i.deleted_at IS NOT NULL` when the new `IssueFilter.Deleted` is set. With `Deleted`, an empty `Statuses` means every status rather than open and waiting, since the point is to find something to restore or purge.
- `ListProjects` excludes deleted projects; a new `ListDeletedProjects` returns only deleted ones, ordered by deleted time, newest first.
- `GetIssue` returns a deleted issue by id. For a live issue it leaves out deleted sub-issues; for a deleted one it returns all of them. Deleted comments are always left out.
- `Issue` and `Project` gain `DeletedAt time.Time`, zero when live.

**Comments have no list of deleted ones.** Restore and purge take a comment id, which the caller has from the delete. Comments are rarely deleted; a lookup can be added if the CLI needs one.

**Deleted project names stay reserved.** The `UNIQUE COLLATE NOCASE` constraint on `projects.name` still applies, so the clash check in `applyProjectRules` reports a deleted holder with its own message ("A deleted project is named Billing migration; restore or purge it."). Freeing the name would mean a partial unique index, which SQLite supports, but a restore could then collide.

**API.** Nine methods, each through `Store.write`: `DeleteIssue`, `RestoreIssue`, `PurgeIssue`, `DeleteProject`, `RestoreProject`, `PurgeProject`, `DeleteComment`, `RestoreComment`, `PurgeComment`. Each returns only an error; callers re-read when they need the row.

## Risks / Trade-offs

- [A read path is added later and forgets `deleted_at IS NULL`] → The filters live in the shared `issueSelect` / `projectColumns` fragments and `ListIssues`; tests in this change assert exclusion through each public read.
- [Purge is irreversible] → It refuses anything not already deleted, so it always takes two calls.
- [Deleted rows accumulate] → At one person's scale this is negligible; a retention purge can come later.

## Migration Plan

`0002_soft_delete.sql` only adds nullable columns, so existing rows read as live. `add-todo-store` is archived before this change so the modified requirements have main specs to apply to.
