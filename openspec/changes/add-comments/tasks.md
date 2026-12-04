## 0. Before starting

- [x] 0.1 Archive `add-backlog-and-someday` and `add-application-shell`, which are implemented, so this change's `mcp` deltas for Instructions and Updating an issue apply over the someday wording. Verify `openspec list` shows neither and `openspec validate add-comments --strict` passes.

## 1. Store

- [x] 1.1 Add `EditComment` with `CommentPatch{Body, IfRevision}` to the store and the `Comments` interface, recording `comment_updated` with the body diff and advancing the issue revision. Add store tests for Editing a comment, Unchanged edit, Editing a deleted comment and Empty edit, and a stale case. Add a comment edit step to `TestIssueRevisions` (Comment edit covered) and the Editing a comment history scenario where the other change kinds are tested. Cover an edit on a deleted issue in `TestEditComment`'s table, since `TestDeletedIssueRefusesWrites` builds no comment before the delete.
- [x] 1.2 Add `Comment` to `IssuePatch` and store it in `UpdateIssue` after `saveIssue`, in the same changeset; a comment-only update inserts the comment and touches the issue. Add store tests for Update with a comment (one changeset holding `issue_updated` and `comment_added`), Stale update with a comment and Comment with no field change.
- [x] 1.3 Read each comment's `via`, edited time and attached change from history in the comments query. Add a store test for Free and attached comments read together, which also checks a deleted and restored comment keeps its `via` and attachment.
- [x] 1.4 Add a live-comment count subquery to `issueColumns` and `CommentCount` to `Issue`. Add a test for Count leaves out deleted comments covering a single read and a list.

## 2. HTTP API

- [x] 2.1 Add `PATCH /api/comments/{id}` with `body`, optional `if_revision`, `reason` and `via`, answering with the comment, and add `EditComment` to the client. Add route tests for Editing a comment over HTTP and Stale comment patch, and extend the invalid-revision table with the comment route.
- [x] 2.2 Accept `comment` in an issue patch, refuse it when adding and refuse null; send `IssuePatch.Comment` from the client. Add tests for Patch with a comment and Comment when adding beside the existing body tests.
- [x] 2.3 Encode and decode `edited_at`, `via`, `change` and `comment_count`. Extend `internal/httpapi/json_test.go`'s issue fixture with a free, an attached and an edited comment, add Free comment to `TestCommentScenarios`, and check `comment_count` 0 in the Adding an issue response test. Extend `TestServicesAgree` with a comment edit and an update with a comment.

## 3. Command line

- [x] 3.1 Add `todos comment edit`, `rm`, `restore` and `purge` under `comment`, keeping `todos comment <id> <text>`. Add tests for Editing a comment from the command line and Deleting and restoring a comment, local and against a server as the suite runs; update the help test's command list.
- [x] 3.2 Add `--comment` (with `-` for standard input) to `edit`, `start`, `done`, `drop`, `reopen` and `wait`, and let it alone satisfy `edit`. Add tests for Done with context and Comment alone through edit.
- [x] 3.3 Print each comment's id, time, entry point, attached reason and edited mark in `todos show`. Add a test for Comment details.

## 4. MCP

- [x] 4.1 Pass `source` to `writing` and record `via` `mcp:<source>`, checking `source` with the store's one-line rule and naming `source` on refusal; `add_todo` passes its existing `source`. Add tests for Entry point with the session's directory and Source on more than one line; keep the existing Entry point recorded test.
- [x] 4.2 Add `add_comment` (`adds` annotations) and `update_comment` (`destructive`, `if_revision` required), each answering with the issue as `get_todo` reads it. Add tests for Recording an event, Two sessions at once, Correcting a comment and Comment edit from a stale read. Update the tool list and Annotations tests for eleven tools.
- [x] 4.3 Add `comment` and `source` to `update_todo`. Add a test for Change with its context; the existing "changed since it was read" test keeps its comment.
- [x] 4.4 Add `history` to `get_todo` and build the trail from `GetIssue`, `History` (every page, filtered on the issue) and `GetPerson` for people the issue does not name. Add tests for History only when asked, Trail of a followed-up item, People by name, Notes edit named only, Deleted comment left out and Comment edit in the trail.
- [x] 4.5 Add the comment rule to the server instructions and the tool descriptions. Extend the instructions test with Comment rule sent and confirm the instruction-size limit test still passes.

## 5. Documentation and verification

- [x] 5.1 Update README, docs/roadmap.md and docs/term-sheet.md for comment editing, attachment, the trail, the new commands and tools, and the rebuild and MCP reconnect step. Verify the docs match the deltas and hold no real task data.
- [x] 5.2 For each added or changed test, break the behaviour it guards on a temporary copy and confirm it fails; fix or delete any that still passes. Record the evidence under `tmp/`.
- [x] 5.3 Run `make check` with Go's test cache on, `openspec validate add-comments --strict` and main-spec validation. Then build the binary and, with `TODOS_DB` set to a scratch database on each call, add an issue, comment on it, edit the comment, mark it done with `--comment`, and read `get_todo` with `history` true through `todos mcp`, checking the trail matches the spec.
