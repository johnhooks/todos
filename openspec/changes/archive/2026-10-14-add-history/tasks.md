## 1. Schema and plumbing

- [x] 1.1 Change `migrate` to run each migration on one connection with foreign keys off, checking `PRAGMA foreign_key_check` before commit and turning them back on after; verify a migration that leaves a dangling reference is rolled back with an error and the version unchanged
- [x] 1.2 Write `migrations/0003_history.sql`: `changesets` and `changes`, and the rebuild of `projects`, `issues` and `comments` with `AUTOINCREMENT`; verify a version 2 database with rows in every table opens at version 3 with every row, id and reference unchanged, no history, and a clean `foreign_key_check`
- [x] 1.3 Add `WithVia` and `WithReason`; have `Store.write` validate them and open the changeset; add `record`; verify a multi-line reason or entry point is rejected with `invalid` on its field and nothing is stored
- [x] 1.4 Add `issueRow.fields()`, `projectRow.fields()` and `diffFields` (priority by name, empty as `null`); verify with a test that each map's keys equal the table's columns minus `id`, `created_at`, `updated_at`, `deleted_at` and `deleted_with`

## 2. Recording

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [x] 2.1 Record `issue_created` and `issue_updated`; verify the Closing an issue, Unchanged update and Rejected update scenarios, and Reason given
- [x] 2.2 Record `label_added`, `label_removed`, `link_added`, `link_removed` and `comment_added`; verify each records its fields on the issue, and the Adding a link scenario
- [x] 2.3 Record `issue_deleted` and `issue_restored` for each issue whose mark changed, and `comment_deleted` and `comment_restored`; verify the One write, several records scenario and that a restore records changes only for the issues brought back
- [x] 2.4 Record the project changes, and `issue_updated` for each issue a project purge clears; verify the Purging a project scenario, including a deleted issue in the project

## 3. Purge, ids and reading

- [x] 3.1 Erase changes in `PurgeIssue`, `PurgeComment` and `PurgeProject` and prune empty changesets; verify the Purged issue and Purged comment scenarios, and that a project purge keeps its issues' changes
- [x] 3.2 Verify the Newest project purged scenario, and the same for an issue and a comment
- [x] 3.3 Implement `History` returning `[]Changeset` with only the matching changes; verify the One timeline, Only the asked-for record and Since a time scenarios, a deleted issue's and project's history, and not-found for a missing issue and project
- [x] 3.4 Verify the Issue from before scenario on an upgraded version 2 database

## 4. Wrap up

- [x] 4.1 Extend `TestInvariantsUnderRandomWrites`: a write adds at most one changeset and a rejected one adds none, no changeset is empty, and no change names an issue or comment that a purge removed; verify by removing one `record` call and seeing the test fail, then restoring it
- [x] 4.2 Update `docs/roadmap.md`: restate the change-log decision as history in the database, replace the `add-change-log` row with `add-history`, and point the end-of-day item in Later at history
- [x] 4.3 Run `go vet ./...` and `go test -race ./...`; verify both pass
