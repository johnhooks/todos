## 1. Codes in `errs`

- [ ] 1.1 Add `internal/errs/codes.go` with the `Code` type implementing `error`, the domain list, every general and domain code the `errors` spec names as an exported constant, `Codes` in the same order, and `Kind`; make `Error.Code` a `Code`, match a `Code` target in `Is`, add `NewField`, rebuild `Field` on it, and remove the `Code*` strings and the `*Error` targets; verify `TestIs` matches a `Code` target through a wrap and refuses a different code, and `go test ./internal/errs` passes

## 2. Store

- [ ] 2.1 Re-code issues: `issueNotFound`, `liveIssue`, deleting a deleted issue, restoring or purging a live one, and the stale check; verify `delete_test.go` "deleting twice" and "purging a live issue", `issues_test.go` "changed since it was read" and the updating a deleted issue case expect the new codes, and add a restoring a live issue case to the restore table (Restoring a live issue)
- [ ] 2.2 Re-code parents: in `parentError` and `checkParent` a missing parent is `issue_not_found`, a deleted one `issue_deleted` with `Parent issue N is deleted.`, a loop `issue_cycle`, all naming `parent_id`, and its own parent stays `invalid`; in `RestoreIssue` test `errs.IssueDeleted` and name `parent_id`; verify `issues_test.go` "error on cycle", "error on own parent" and a missing parent case, and `delete_test.go` "add with deleted parent", "move under deleted parent" and "parent still deleted", each checking code and field (Own parent, Parent loop, Missing parent, Deleted parent, Parent still deleted)
- [ ] 2.3 Re-code projects: `project_not_found`, `project_deleted`, `project_not_deleted`, `project_exists` naming `name`, and in `projectExists` a missing or deleted project naming `project_id`; verify the project rows of `delete_test.go`, `names_test.go` "error on name held by a deleted project", `issues_test.go` "error on missing project" (now `project_not_found` naming `project_id`), `store_test.go` "unknown project on issue" and `history_test.go` "missing project" (Purging a live project, Moving an issue into a deleted project, Name held by a deleted project, Missing project)
- [ ] 2.4 Re-code comments, labels and links: `comment_not_found`, `comment_deleted`, `comment_not_deleted`, `label_not_found`, `link_not_found`, `link_exists` naming `url`, and two links with one ref in one add as `invalid` naming `url`; verify `comments_test.go` "purging a live comment" and "deleting twice", `links_test.go` "same ref twice on one issue", "error on two links with the same ref" and "error on removing a link the issue lacks", and add a link removed from a missing issue case (Purging a live comment, Deleting a comment twice, Same ref twice in one add, Ref the issue already has, Link the issue lacks, Link on a missing issue)
- [ ] 2.5 Re-code relations: `relation_not_found`, `relation_exists` for a second relation and for a second original, `relation_cycle` for a blocking loop, and `relation_chain` for a duplicate that would chain; verify `relations_test.go` "second relation between the same issues", "duplicate of a duplicate", the second original case, `TestBlockingLoopAfterDelete` and `TestBlockingLoopPreservedPaths` expect the new codes (Second relation between the same issues, Blocking loop, Duplicate of a duplicate)
- [ ] 2.6 Refuse a newer database as `upgrade_needed`; verify `TestOpenRefusesNewerDatabase` expects the code and that the file is unchanged (Newer database)
- [ ] 2.7 Verify `log_test.go` "rejected write" logs outcome `issue_deleted` at `info`, and run `go test ./internal/store` (Rejected write in `logging`)

## 3. HTTP API

- [ ] 3.1 Move `forbidden`, `method_not_allowed` and `too_large` to `errs`, key the status table by `errs.Kind`, and answer 500 for a kind with no row; verify `TestErrors`, `TestLocalRequestProtection` and `TestTooLargeClosesConnection` still pass
- [ ] 3.2 Add a test that every code in `errs.Codes` except `usage`, `address_in_use` and `upgrade_needed` answers a status other than 500; verify it fails when one row is removed from the table
- [ ] 3.3 Add the Missing record and missing path and Deleted record scenarios to `TestErrors`, expect `issue_stale` in `issues_test.go` "stale patch", and update `TestServicesAgree` to the new codes; verify `go test ./internal/httpapi ./internal/store` passes against both the store and the client

## 4. MCP

- [ ] 4.1 Give `project_not_found` and `project_deleted` naming `project` in `projectID` through `NewField`; verify the Unknown project and Deleted project tests
- [ ] 4.2 Say to read again and retry on `issue_stale` in the instructions and `update_todo`'s description; verify "capture rule sent" checks for `issue_stale`, the Changed since it was read tool test expects `issue_stale`, and the Unknown issue test expects `issue_not_found`

## 5. Command line

- [ ] 5.1 Take `usage` from `errs`, and give `address_in_use` for a port in use in `serve`; verify `TestServeAddressInUse` checks the code with `--json` (Address taken)
- [ ] 5.2 Drop the deleted-issue check in `link` and `unlink`: end the command on `issue_not_found` or `issue_deleted` from a write, and record any other failure for its link; verify `TestLinkDeletedIssue` reports `issue_deleted` once for several links, and a missing issue is reported once
- [ ] 5.3 Verify `cli_test.go` "error as JSON" expects `issue_not_found` and `names_test.go` "wrong state by name" expects `project_not_deleted`, and add a test that a command on a newer database prints the message with no log path and exits 1 (Error as JSON, Wrong state by name, Newer database in `errors`)

## 6. Docs and wrap up

- [ ] 6.1 Write `docs/errors.md` as the design describes, naming no other project; verify its kinds and domains match `codes.go` and the `errors` spec
- [ ] 6.2 Add to `AGENTS.md` that `docs/errors.md` is read before adding an error or a code, and add the change to `docs/roadmap.md`; verify both read correctly
- [ ] 6.3 Run `make check`, and search `internal` for `CodeConflict`, `errs.Conflict` and `"conflict"`; verify the check passes and the search finds nothing
