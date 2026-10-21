## Context

See proposal.md for why. `internal/store/migrations` holds `0001_initial.sql` to `0008_private_notes.sql`, embedded and applied in order by `migrate`, each in its own transaction with foreign keys off and checked before commit; `user_version` records the last applied. Several migrations rebuild tables (`0003` and `0006` copy `projects`, `issues`, `labels` and others into new tables), and columns added late sit at the end of their tables (`changes.related_id`, `changes.person_id`, `people.private_notes`). Five tests build a database from the first few migrations to prove an upgrade: `TestUpgradeKeepsData`, `TestHistoryUpgrade`, `TestRelationsUpgrade`, `TestNameKeysUpgrade` with `TestNamesThatClashUnderTheNewRules`, and `link_label_ids_test.go`; the startup log test does the same from version 2. `TestMigrationLeavingBrokenReference` and `TestOpenRefusesNewerDatabase` test the runner itself.

## Goals / Non-Goals

**Goals:**
- One schema file that a reader takes in at once, building exactly the schema the eight build today.
- The runner, its guarantees and their tests kept for the first real upgrade.

**Non-Goals:**
- Any schema change. `add-issue-people` and `add-person-identities` make theirs after this, as edits to the one file.
- Opening databases made by the eight migrations.

## Decisions

### Same schema, written as designed

`0001_initial.sql` creates each table once, in the order their references need, with its final columns in a reading order (a late column moves beside the ones it belongs with), its constraints and its indexes. Comments keep only why: ids that are never reused, keys folded for uniqueness, `changes` naming records without foreign keys, the direction of a relation, NULL identities in a UNIQUE column. History such as "rebuilt with AUTOINCREMENT so" goes. The file keeps its name, so `TestMigrationLeavingBrokenReference` and anything else reading it still finds it.

Column order changes nothing the code sees: every query names its columns, and `TestFieldListsMatchColumns` compares by name.

### Proving the schema is the same

Once, while applying, a database built by the eight migrations and one built by the new file are compared table by table through `pragma_table_info`, `pragma_index_list` with `pragma_index_info`, and `pragma_foreign_key_list`, ignoring column order. The comparison is a throwaway check, not a kept test: after this change the eight no longer exist to compare against, and the existing tests on every table catch a real difference.

### Version 1, existing databases removed

The one file is version 1. A database made by the eight is at version 8 and is refused as newer, by the existing check, without being touched. Removing it is the owner's step; nothing real is stored in one.

Alternative: number the file `0008` so version 8 databases open untouched. Their columns sit in the old order, and the next in-place schema edit would leave them behind anyway, so they would have to go then; it would only confuse the numbering.

### Upgrade tests on test migrations

The runner's behaviour is tested with migrations written in the test, through `open(ctx, path, fstest.MapFS{...})`, as `TestMigrationLeavingBrokenReference` already does:

- Older database: a two-step set; data stored at version 1 survives the upgrade to 2.
- Names that clash under the new rules: a step that adds a folded UNIQUE key over two names that fold alike fails, and the file is unchanged. This is the failure inside a statement, beside the broken foreign key the runner's own check catches.
- Upgrade, in `logging`: a database at version 2 opened with a three-step set logs the upgrade from 2 to 3.

The tests of the old steps themselves go: `TestHistoryUpgrade`, `TestRelationsUpgrade`, `TestNameKeysUpgrade`, `link_label_ids_test.go`, and the helpers only they use (`openAt`, `beforeNameKeys`, `oldProjects`, `oldLabels`, `oldChanges`).

### Editing in place until real items are stored

The roadmap's working rules gain one: until real items are stored, which happens when the list moves out of `tmp/TODO.md`, a change that alters the schema edits `0001_initial.sql` and its proposal says to recreate local databases. A deploy is not the trigger: the list can move into a local database long before one. The version stays 1 across such edits, so a database made before one opens as current and fails at its first query; the rule covers that, not the runner. Once real items are stored, every schema change is a new migration that keeps data.

## Risks / Trades-offs

- [The new file differs from the eight in a way the tests miss, such as a missing index] → The one-off comparison checks columns, indexes and foreign keys table by table before the old files go.
- [A local database with something worth keeping] → The owner said none exists; the refusal leaves the file untouched, so one found later can still be read with the previous version.

## Tests

Following `docs/testing.md`, only the store's tests change, and only those built on the old migrations:

- `store_test.go`: Older database rewritten on test migrations; Newer database and the broken reference test unchanged.
- `names_test.go`: Names that clash under the new rules rewritten on test migrations; the upgrade of real names removed.
- `log_test.go`: Upgrade rewritten on test migrations.
- Removed: `TestHistoryUpgrade`, `TestRelationsUpgrade`, `link_label_ids_test.go` and their helpers; the history scenarios they proved are removed in the `history` delta.
- Every other test runs unchanged on the one schema, which is the proof that behaviour did not change.
