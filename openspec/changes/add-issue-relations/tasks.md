## 1. Schema and history

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [ ] 1.1 Write `migrations/0005_relations.sql` (table, pair index, `changes.related_id` and its index); verify a version 4 database with rows opens at version 5 with every row unchanged, and that inserting the same pair in reverse fails on the index
- [ ] 1.2 Add `RelatedID` to `changeRow` and `Change`, write it in `record` and read it in `History`; verify an existing change kind still reads back with `RelatedID` 0

## 2. Store

- [ ] 2.1 Add `RelationKind`, `AddRelation` and `RemoveRelation` with the live, self, one-per-pair and kind checks, touching both issues and recording a change on each end; verify the Blocks from both sides, Unknown kind, Second relation between the same issues, Deleted issue, Either order and Adding a relation scenarios, and removing a missing relation
- [ ] 2.2 Add the `blocks` loop check; verify the Blocking loop scenario and that a loop through a deleted issue is not reported
- [ ] 2.3 Add the duplicate rules and the drop in the same write; verify the Marking a duplicate scenarios in both specs, Duplicate of a duplicate, Second original, an issue with duplicates refused as one, a done issue marked a duplicate keeping `done`, and removing the relation leaving status unchanged
- [ ] 2.4 Add `BlockedBy` to listed issues and a `blocked` field to the issue view taking `is` true or false; verify the Blocker closed and Blocked list scenarios, `blocked is false` leaving out blocked issues, and a deleted blocker not counting
- [ ] 2.5 Add `Relations` to `IssueDetail`; verify the Detail from the blocked side and Other issue deleted and restored scenarios, and all five side-relative kinds
- [ ] 2.6 Remove relations and related changes in `PurgeIssue`; verify the Purged blocker and Purged end of a relation scenarios, and that a purged sub-issue's relations go too
- [ ] 2.7 Extend `TestInvariantsUnderRandomWrites` with relation writes and checks: no relation has a missing end, no pair has two relations, no live `blocks` loop exists, and no change's `related_id` names a missing issue; verify by removing the purge's relation delete and seeing the test fail, then restoring it
- [ ] 2.8 Add relations to the no-content log test and to the ids-never-reused test

## 3. Command line

- [ ] 3.1 `todos relate` and `todos unrelate`; verify the Relate from the command line and No kind given scenarios, several kind flags rejected, and `--json` printing both issues
- [ ] 3.2 `list --blocked`, `blocked by` in list details, `blocked_by` in JSON, and the Relations section and `relations` in `show`; verify the Blocked in the list scenario and the JSON fields

## 4. Wrap up

- [ ] 4.1 Add the `add-issue-relations` row to phase 2 of `docs/roadmap.md` after `add-list-query` and remove the relations item from Later
- [ ] 4.2 Run `go vet ./...` and `go test -race ./...`; verify both pass
