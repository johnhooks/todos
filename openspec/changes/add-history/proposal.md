## Why

The store keeps only the current state. Once an issue is closed, moved or edited there is no way to see what it was before, when it changed, or which session changed it, and the planned end-of-day summary has nothing to read. The roadmap planned this as a change log in a file; recording it in the database instead makes it atomic with the change and lets an issue's history be read back in one query.

## What Changes

- Every write to an issue, project, comment, label assignment or link records a history event in the same transaction: when, the entry point it came through, an optional reason, and for each changed field its old and new value.
- An issue's history includes its comments, links and labels, so it reads as one timeline.
- History can be read for one issue, for one project, or for everything since a given time.
- Purging an issue, project or comment erases its history; purge means gone for good.
- History starts when this change is installed. Records that already exist get no back-filled events.
- The roadmap's `add-change-log` becomes `add-app-log`: an ordinary diagnostic log on stderr, not a record of changes. The roadmap's "every change is logged in a file" decision is restated.

Not in this change: undoing a change from its history; recording refreshes of cached link state, which are a cache and not a change.

## Capabilities

### New Capabilities
- `history`: the events recorded for every change, what each holds, how they are read, and when they are erased.

### Modified Capabilities
None.

## Impact

- Migration `0003_history.sql`: an `events` table.
- `internal/store`: every write path records events; the entry point and reason travel on the context, so no existing method signature changes; a new history read.
- `docs/roadmap.md`: decision and phase 1 rows updated.
- No new dependencies.
