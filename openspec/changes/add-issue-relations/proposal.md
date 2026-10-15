## Why

The only relation between issues today is parent and child. Real follow-ups also form chains: rebasing a pull request blocks deploying it, which blocks closing out the release; two notes turn out to be the same task. Without relations these show up only as prose in notes, so the list cannot say what is ready to work on or keep a duplicate pointing at its original.

## What Changes

- Issues can be related in three ways: one issue **blocks** another (read from the other side as **blocked by**), two issues are **related**, or one issue is a **duplicate of** another.
- Two issues have at most one relation. A `blocks` chain cannot loop back on itself.
- Marking an issue a duplicate drops it in the same write if it is open or waiting. A duplicate's original must not itself be a duplicate.
- An issue is **blocked** while it has a live blocker that is open or waiting; this is derived, not a status. Lists can show only blocked issues, and every listed issue carries the ids of its open blockers.
- An issue's detail shows its relations from its own side, with the other issue's title and status. Relations to deleted issues are hidden until those issues are restored.
- History records `relation_added` and `relation_removed` on both issues. Purging an issue removes its relations and every change that names it, on either end.
- The command line gains `todos relate <id> --blocks|--blocked-by|--related|--duplicate-of <id>`, `todos unrelate <id> <id>`, `todos list --blocked`, and relations in `todos show` and in the list's details and JSON.
- The roadmap's Later item for relations becomes this change, placed after `add-list-query`.

Not in this change: relations between projects; relations to links or other outside things (links already cover those); reopening an issue when its duplicate mark is removed.

## Capabilities

### New Capabilities
- `issue-relations`: the kinds of relation between issues, their rules, how they are read and listed, what deleting and purging do to them, and the commands that manage them.

### Modified Capabilities
- `history`: two new change kinds for relations, purge erasing changes that name a purged issue from the other end, and relation ids never reused.

## Impact

- Migration `0005_relations.sql`: `issue_relations` table, and a `related_id` column on `changes`.
- `internal/store`: relation writes, reads, a `blocked` field in the issue view, purge and history.
- `internal/cli`: `relate`, `unrelate`, `list --blocked`, relations in `show` and in list output.
- `docs/roadmap.md`: new phase 2 row; the Later item removed.
- Depends on `add-cli-issues`, `add-list-query` and `fix-link-label-ids` being applied first. No new dependencies.
