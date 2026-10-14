## 1. Schema

- [ ] 1.1 Add `migrations/0002_soft_delete.sql` (`deleted_at` on issues, projects and comments; `deleted_with` on issues); verify a version 1 database with an issue, a project and a comment opens at version 2 with all three live

## 2. Issues

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [ ] 2.1 Add `DeletedAt` to `Issue`, the deleted columns to `loadIssueRow`, and a `liveIssue` check returning a safe conflict; call it from `UpdateIssue`, `AddComment`, `AddLabel`, `RemoveLabel`, `AddLink`, `RemoveLink` and `checkParent`; verify one case per call against a deleted issue, including the Updating a deleted issue and Deleted parent scenarios
- [ ] 2.2 Implement `DeleteIssue` marking the issue and its live descendants with one `deleted_at` and `deleted_with`; verify the Deleting a sub-tree and Deleting twice scenarios and not-found
- [ ] 2.3 Implement `RestoreIssue` clearing rows with `deleted_with` equal to the issue's id, refusing a live issue or a deleted parent; verify the Restoring a sub-tree (every field equal to before), Sub-issue deleted earlier and Parent still deleted scenarios
- [ ] 2.4 Implement `PurgeIssue` removing the subtree's comments, links and label assignments, then the issues, refusing a live issue; verify the Purging a deleted issue and Purging a live issue scenarios

## 3. Reads

- [ ] 3.1 Exclude deleted issues from `ListIssues`, the sub-issue counts in `issueSelect`, the link-ref filter, project issue counts and `ListLabels` counts; verify the Hidden from the list, Sub-issue counts and Deleted issue not counted scenarios, and that a deleted issue no longer counts toward its project
- [ ] 3.2 Add `IssueFilter.Deleted` (only deleted issues, every status when `Statuses` is empty); verify the Listing deleted issues scenario
- [ ] 3.3 Return a deleted issue from `GetIssue` with `DeletedAt`, leave deleted sub-issues out of a live issue's detail and keep them in a deleted one's; verify the Getting a deleted issue scenario and both sub-issue cases

## 4. Comments

- [ ] 4.1 Implement `DeleteComment`, `RestoreComment` and `PurgeComment`, each bumping the issue's `updated_at` and refusing a comment on a deleted issue; leave deleted comments out of `GetIssue`; verify the Deleted comment hidden, Restoring a comment and Purging a live comment scenarios, and the deleted-issue refusal

## 5. Projects

- [ ] 5.1 Add `DeletedAt` to `Project`, a `liveProject` check used by `UpdateProject` and `projectExists`, and the deleted-name message in the clash check; verify the Moving an issue into a deleted project and Name held by a deleted project scenarios and updating a deleted project
- [ ] 5.2 Implement `DeleteProject`, `RestoreProject` and `PurgeProject` (clearing `project_id` and bumping `updated_at` on its issues); verify the Issues survive a delete, Purging a project and Purging a live project scenarios
- [ ] 5.3 Exclude deleted projects from `ListProjects` and add `ListDeletedProjects`, newest first; return a deleted project from `GetProject` with `DeletedAt`; verify the Hidden from the list scenario and both reads

## 6. Wrap up

- [ ] 6.1 Run `go vet ./...` and `go test -race ./...`; verify both pass
- [ ] 6.2 Add `add-delete` to phase 1 in `docs/roadmap.md`
