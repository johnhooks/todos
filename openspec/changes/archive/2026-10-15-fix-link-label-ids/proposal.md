## Why

Links and labels still use reusable SQLite row IDs. Removing the newest link can let an old reference identify a different link later; both tables should have the same stable-ID guarantee as the other records.

## What Changes

- Rebuild links and labels with `INTEGER PRIMARY KEY AUTOINCREMENT`, preserving rows, relationships, constraints and indexes.
- Extend the IDs-never-reused requirement to links and labels from the migration onward.
- Keep the composite key on `issue_labels`; it has no independent ID.
- Move the pending issue-relations migration to 0005, after this change's 0004 migration.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `history`: extend the stable-ID guarantee to links and labels, with an explicit upgrade boundary for these newly protected tables.

## Impact

- New migration `0004_link_label_ids.sql` and store regression tests. No API or dependency changes.
- Update the roadmap and pending `add-issue-relations` migration references.
- Previously deleted link and label IDs cannot be recovered from the old schema; the guarantee covers records present at upgrade and IDs assigned afterward.
