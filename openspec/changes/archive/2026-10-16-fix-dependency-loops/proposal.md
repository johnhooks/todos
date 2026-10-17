## Why

The dependency check ignores deleted issues even though their relations are preserved. Deleting the middle issue in a chain, adding a reverse dependency, and restoring it can leave every issue blocked by another in a loop.

## What Changes

- Check new blocking relations against all preserved blocking relations, including paths through deleted issues and closed issues.
- Reject a relation that completes such a loop before changing either issue or recording history.
- Keep deleted issues hidden from active blockers and relation displays; restoring them still restores their preserved relations.
- Cover the delete, relate, restore sequence with regression tests.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `issue-relations`: Clarify that loop prevention includes preserved paths through deleted issues, rather than only the visible dependency graph.

## Impact

Changes `internal/store/relations.go` and relation regression tests, with CLI coverage for the reported sequence. No schema migration, new dependency, or command syntax change is needed. Previously accepted loop-closing additions will return a conflict. Existing loops are not automatically repaired.
