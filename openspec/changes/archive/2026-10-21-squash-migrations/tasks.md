## 1. One schema

- [x] 1.1 Write `internal/store/migrations/0001_initial.sql` building today's schema in one pass, with comments that say why; verify, with a throwaway comparison before deleting anything, that a database it builds matches one built by `0001` to `0008` in every table's columns, indexes and foreign keys, ignoring column order
- [x] 1.2 Delete `0002_soft_delete.sql` to `0008_private_notes.sql`; verify `go test ./internal/store` runs every test that does not build on the old migrations unchanged and passing

## 2. Upgrade tests

- [x] 2.1 Rewrite `TestUpgradeKeepsData` on test migrations: data stored at version 1 survives the upgrade to version 2 (Older database); verify it fails when the runner skips a step
- [x] 2.2 Rewrite `TestNamesThatClashUnderTheNewRules` on test migrations: a step adding a folded UNIQUE key over names that fold alike fails and leaves the file unchanged (Names that clash under the new rules); verify it fails when the runner commits a failed step
- [x] 2.3 Rewrite the startup log test on test migrations: a version 2 database opened with three steps logs the upgrade from 2 to 3 (Upgrade, in `logging`)
- [x] 2.4 Remove `TestHistoryUpgrade`, `TestRelationsUpgrade`, `TestNameKeysUpgrade`, `link_label_ids_test.go`, and `openAt`, `beforeNameKeys`, `oldProjects`, `oldLabels` and `oldChanges`; verify `TestMigrationLeavingBrokenReference`, `TestOpenRefusesNewerDatabase` and `TestIdsNeverReused` (the Ids are not reused scenarios) still pass

## 3. Wrap up

- [x] 3.1 On `docs/roadmap.md`, mark `squash-migrations` done and add the working rule on editing the schema in place until real items are stored; verify they read correctly
- [x] 3.2 Run `make check`; verify it passes
