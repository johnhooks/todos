## 1. Schema and plumbing

- [ ] 1.1 Add `migrations/0003_history.sql` (the `events` table and its three indexes); update the version expectations in `store_test.go` and verify a version 2 database with an issue opens at version 3 with no events
- [ ] 1.2 Add `WithVia` and `WithReason`, validate the reason in `Store.write` before the callback runs, and add `record`; verify a multi-line reason is rejected with `invalid` on field `reason` and nothing is stored
- [ ] 1.3 Add `issueRow.fields()`, `projectRow.fields()` and `diffFields` (priority by name, empty as `null`); verify with a test that each map's keys equal the table's columns minus `id`, `created_at`, `updated_at`, `deleted_at` and `deleted_with`

## 2. Recording

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [ ] 2.1 Record `issue_created` and `issue_updated` from `AddIssue` and `UpdateIssue`; verify the Closing an issue, Unchanged update and Rejected update scenarios, and that via and reason from the context are stored (Reason given)
- [ ] 2.2 Record `label_added`, `label_removed`, `link_added`, `link_removed`, `comment_added`; verify each records its fields on the issue, and the Adding a link scenario
- [ ] 2.3 Record `issue_deleted` and `issue_restored` for each issue whose mark changed, and `comment_deleted` and `comment_restored`; verify the Deleting a sub-tree scenario and that restoring records events only for the issues brought back
- [ ] 2.4 Record `project_created`, `project_updated`, `project_deleted` and `project_restored`, and `issue_updated` for each issue a project purge clears; verify the Purging a project scenario, including a deleted issue in the project

## 3. Purge and reading

- [ ] 3.1 Erase events in `PurgeIssue`, `PurgeComment` and `PurgeProject` as the design describes; verify the Purged issue and Purged comment scenarios, and that a project purge keeps its issues' events
- [ ] 3.2 Implement `History` with `HistoryFilter{IssueID, ProjectID, Since}`, oldest first, decoding `changes` into `map[string]Change`; verify the One timeline and Since a time scenarios, reading a deleted issue's history, and not-found for a missing issue and project
- [ ] 3.3 Verify the Issue from before scenario: write a version 2 database with an issue using SQL, open it, set the issue `done`, and check its history holds one `issue_updated` event

## 4. Wrap up

- [ ] 4.1 Extend `TestInvariantsUnderRandomWrites`: every successful write adds at least one event, every rejected write adds none, and no event names an issue or comment that a purge removed; verify by removing one `record` call and seeing the test fail, then restoring it
- [x] 4.2 Update `docs/roadmap.md`: restate the change-log decision as history in the database with diagnostics on stderr, replace the `add-change-log` row with `add-history`, add a planned `add-app-log` row (`TODOS_LOG_LEVEL`; each interface logs an internal error once, with its attrs), and point the end-of-day item in Later at history
- [ ] 4.3 Run `go vet ./...` and `go test -race ./...`; verify both pass
