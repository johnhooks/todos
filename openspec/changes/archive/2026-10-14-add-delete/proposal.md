## Why

The store has no way to remove anything. An issue, project or comment added by mistake can only be dropped or left in place, so mistakes clutter the list and its counts. Deleting should be undoable by default, with a permanent removal kept as a deliberate second step.

## What Changes

- **Soft delete** for issues, projects and comments: the record is marked deleted, disappears from normal reads and counts, and can be restored.
- **Restore** brings a soft-deleted record back as it was.
- **Purge** permanently removes a record, and is allowed only on one that is already soft-deleted.
- Deleting an issue takes its whole subtree of sub-issues with it; restoring it brings back the sub-issues deleted with it; purging it removes the subtree with its comments, links and label assignments.
- Deleting a project leaves its issues alone. They keep the project until it is purged, which removes the project from them.
- Listing issues and projects can return only deleted records, so they can be found for restore or purge.
- **BREAKING** (spec only): the requirements that issues, projects and comments are never deleted are replaced. No existing data or call changes behaviour.

Not in this change: CLI commands for delete, restore and purge (`add-cli-issues`); automatic purge after a retention period; deleting labels or links (links already have remove; labels are unused names and cost nothing).

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `todo-store`: issues and comments can be soft-deleted, restored and purged; deleted issues are excluded from reads, filters and counts; sub-issue rules cover deleted parents.
- `projects`: projects can be soft-deleted, restored and purged; deleted projects are excluded from lists and cannot take new issues.
- `labels`: label counts exclude deleted issues.

These capabilities exist only in the unarchived `add-todo-store` change, so `add-todo-store` is archived before this one.

## Impact

- Migration `0002_soft_delete.sql`: a nullable `deleted_at` column on `issues`, `projects` and `comments`.
- `internal/store`: new `Delete`, `Restore` and `Purge` operations for each of the three; every read and count filters out deleted rows; writes reject deleted targets.
- No new dependencies.
