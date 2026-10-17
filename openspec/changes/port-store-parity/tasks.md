## 1. Links

- [ ] 1.1 Port `internal/links` as `parseLink` and `linkRef` in `link/domain`, with a POSIX path `clean` and `~/` resolved under a given home; verify Go's `TestParse` and `TestRef` cases and the `FuzzParse` seeds, the plain URL ref taken from the input up to its fragment, and the Path under home and No home set scenarios
- [ ] 1.2 Add `HOME` to `wrangler.jsonc` `vars` (unset), regenerate types, and bind it in the container; verify a container with and without it
- [ ] 1.3 Write the link repository and `AddLink` and `RemoveLink`, and accept links on `AddIssue` in the same write; verify Go's `TestIssueLinks`, `TestAddIssueWithLinks` and `TestRejectedLinkIsNotLogged` cases, including the Links with a new issue scenario
- [ ] 1.4 Add links to the issue detail and the `link` field to the issue list spec and SQL; verify the Filter by link scenario and that the list-definition test covers the field

## 2. Relations

- [ ] 2.1 Write the relation kinds and sides, the `RelationRepository` port with its recursive `reaches`, and `RelationRules`; verify the self, one-per-pair, duplicate-chain and loop rules in domain tests with an in-memory repository and against SQLite
- [ ] 2.2 Write `AddRelation` and `RemoveRelation`, dropping a new duplicate and marking both issues updated; verify Go's `TestAddRelation`, `TestDuplicates`, `TestBlockingLoop`, `TestBlockingLoopAfterDelete`, `TestBlockingLoopPreservedPaths`, `TestRelationChanges` and `TestChangesWithoutRelatedIssue` cases, including the Blocking loop through a deleted issue scenario
- [ ] 2.3 Add relations to the issue detail, `blocked_by` to list items and the `blocked` field to the issue list; verify Go's `TestBlockedIssues` and `TestReadingRelations` cases and the Blocked issues, Relations from each side and Relation to a deleted issue scenarios

## 3. Deleting, restoring and purging

- [ ] 3.1 Add `erase` and `pruneEmpty` to the `History` port, following the history spec's purge rules; verify them against SQLite
- [ ] 3.2 Write `DeleteIssue`, `RestoreIssue` and `PurgeIssue`, binding sub-trees as one JSON array; verify Go's `TestDeleteIssue`, `TestRestoreIssue`, `TestPurgeIssue`, `TestDeletedIssueRefusesWrites`, `TestDeletedIssuesInReads`, `TestPurgeRelations`, `TestDeleteRestoreChanges` and `TestPurgeErasesHistory` cases, the Delete and restore a sub-tree and Purge erases history scenarios, and a purge of a sub-tree of more than 100 issues
- [ ] 3.3 Write `DeleteComment`, `RestoreComment` and `PurgeComment`; verify Go's `TestDeleteComment` cases
- [ ] 3.4 Write `DeleteProject`, `RestoreProject` and `PurgeProject`; verify Go's `TestDeleteProject` cases, that purging keeps the project's issues and their history, and that a deleted project's name stays taken

## 4. Issues, projects and labels

- [ ] 4.1 Let `UpdateIssue` move an issue to another parent or to none, refusing a missing or deleted parent and one that would make it its own ancestor; verify Go's `TestSubIssues` and `TestUpdateIssue` cases for parents
- [ ] 4.2 Write `UpdateProject`, and getting a project by id and finding one by name ignoring ASCII case, deleted or not; verify Go's `TestUpdateProject`, `TestReadingProjects` and `TestIssuesInProjects` cases and the Project by name and Project found by name ignoring case scenarios
- [ ] 4.3 Write the label list with open and waiting live issue counts, ordered by name; verify Go's `TestListLabelsCounts` cases and the Label counts scenario

## 5. Workspace and HTTP

- [ ] 5.1 Add the Workspace RPC methods for every new use case and read, each checking its arguments on arrival as the `worker` spec's RPC inputs requirement says; verify each through the object, including a wrong type, an unknown key and their other error outcomes
- [ ] 5.2 Add the HTTP routes the `worker` spec lists, each with its allowed body keys, `reason` recorded with `api`, 201 on create and 204 on purge, and 405 for other methods; verify the Moving to another parent, Adding a link, Purging an issue and Unsupported edit scenarios and one success and one refusal per route end to end

## 6. Wrap up

- [ ] 6.1 List the new routes and `HOME` in `README.md` and add `port-store-parity` to `docs/roadmap.md`; verify both read correctly
- [ ] 6.2 Run `make check` and `pnpm coverage`; verify both pass and the new packages' branches are covered apart from defensive ones
