## Why

The store keeps only the current state. Once an issue is closed, moved or edited there is no way to see what it was before, when it changed, or which session changed it, and the planned end-of-day summary has nothing to read. The roadmap planned this as a change log in a file; recording it in the database instead makes it atomic with the change and lets an issue's history be read back in one query.

## What Changes

- Every write to an issue, project, comment, label assignment or link records a changeset in the same transaction: when, the operation, the entry point it came through and an optional reason, with one change per record touched holding each changed field's old and new value. Grouping by write is what a later undo needs.
- An issue's history includes its comments, links and labels, so it reads as one timeline.
- History can be read for one issue, for one project, or for everything since a given time.
- Purging an issue, project or comment erases its history; purge means gone for good.
- History starts when this change is installed. Records that already exist get no back-filled history.
- Ids of issues, projects and comments are never reused after a purge, so an id in history always names the same record.
- The roadmap's `add-change-log` is replaced by this change; diagnostics belong to `add-log`. The roadmap's "every change is logged in a file" decision is restated.

Not in this change: undoing a change from its history; recording refreshes of cached link state, which are a cache and not a change.

## Capabilities

### New Capabilities
- `history`: the changesets and changes recorded for every write, what each holds, how they are read, when they are erased, and that ids are never reused.

### Modified Capabilities
None.

## Impact

- Migration `0003_history.sql`: `changesets` and `changes` tables, and `projects`, `issues` and `comments` rebuilt with `AUTOINCREMENT`; the migration runner turns foreign keys off around each step.
- `internal/store`: every write path records its changes; the entry point and reason travel on the context, so no existing method signature changes; a new history read.
- `docs/roadmap.md`: decision and phase 1 rows updated.
- No new dependencies.
