## Why

Eight migrations carry the history of a schema no real database has held: each built on the last, and some exist only to move data out of an earlier shape. Every new change has to reason about upgrading data nobody has, and tests exercise those old steps. The next changes, `add-issue-people` and `add-person-identities`, reshape tables; written as edits to one schema they are simple, while written as migrations they each carry an upgrade path for nothing. Until real items are stored, the schema should read as designed.

## What Changes

- One migration, `0001_initial.sql`, builds the schema as it stands today: the same tables, columns, constraints and indexes, with comments that say why rather than how it got there. `0002` to `0008` go.
- **BREAKING**: every existing database has to be removed. One written by the eight migrations is at version 8, which this todos refuses as written by a newer version; nothing real is stored in one yet.
- Until real items are stored, a schema change edits `0001_initial.sql` in place; the migration runner stays for the upgrades after it.
- Tests that only exercise the old upgrades go. The runner keeps its tests, on migrations written for the test: an upgrade that keeps data, an upgrade the data refuses that leaves the file unchanged, a newer database refused, and the upgrade's log line.
- `history` drops what only an upgraded database needed: the clause and scenario on links and labels upgraded from reusable ids, and the requirement on records stored before history existed.
- The roadmap gains this change, `add-issue-people` in place of `link-issues-to-people`, `add-person-identities`, and the rule on editing the schema in place.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `history`: ids are never reused, without the upgrade clause; no requirement for records from before history.

## Impact

- `internal/store/migrations`: one file in place of eight.
- `internal/store` tests: the upgrade tests rewritten on test migrations or removed.
- `docs/roadmap.md`: the rows and the rule.
- Local databases: removed and created anew.
- No change to behaviour, the command line, the HTTP API or MCP; no new dependency.
