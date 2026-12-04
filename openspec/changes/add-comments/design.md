## Context

See proposal.md for why. The store already has what this change builds on:

- `comments` (id, issue, body, created and deleted times) and `AddComment`, `DeleteComment`, `RestoreComment` and `PurgeComment` in `internal/store/comments.go`. The HTTP API exposes all four; the command line only adds.
- History: one `changesets` row per write (time, op, `via`, `reason`) and one `changes` row per record touched. A comment's addition is a `comment_added` change carrying `comment_id`. Writes take the SQLite write lock at BEGIN (`_txlock=immediate`), so `record` attaches each change to the newest changeset, the current write's.
- `touchIssue` advances `revision` and sets `updated_at`; every comment write calls it, and keeps doing so.
- MCP writes record `via` `mcp`; the HTTP API records the body's `via` or `api`; the command line records `cli`.
- `add-backlog-and-someday` and `add-application-shell` are implemented but not archived. This change's `mcp` deltas for Instructions and Updating an issue are written over `add-backlog-and-someday`'s versions, so that change must be archived first.

## Goals / Non-Goals

**Goals:**
- A comment and the change it explains are stored in one write and read back together.
- Editing a comment loses nothing: the old body stays in history.
- Authorship, attachment and edited time come from the history already recorded, with no migration.

**Non-Goals:**
- A trail in the HTTP API, command line or web page. The trail is built in the MCP layer; it can move into the store when a second reader needs it.
- Backfilling `mcp:<source>` onto old changesets. Old writes read as `mcp`.
- Deleting comments over MCP.

## Decisions

### Comments are part of the issue's version

Every comment write, edits included, advances the issue's revision. A comment can change what the next write should be ("hold off, legal hasn't signed"), so a session holding an older read should reread and see it. The cost that made this look wrong, an agent's own comment making its next update stale, goes away because `update_todo` carries the comment in the same write and every write answers with the new revision. What is left is another session commenting between a read and a write, which is rare on one person's list and is the case the reread is for.

Alternative: comments outside the revision, or a revision per comment. Rejected: the first hides new context from a session about to act; the second guards edits but still hides new comments, and adds a second precondition to track.

### Attachment, author and edited time are read from history

A comment's `comment_added` change names its changeset. The comment's `via` is that changeset's `via`. The comment is attached when the same changeset also holds an `issue_updated` change for the comment's issue; that change gives the field diffs and the changeset gives the reason. The edited time is the time of the comment's newest `comment_updated` change. The comments read does all of this in its one query.

This holds because history concerning a live comment is erased only by purges: purging the comment removes it along with its changes, purging its issue removes both, and purging a person or project erases only that record's own changes. Every comment has had a `comment_added` change since the first migration.

Alternatives: `changeset_id` and `edited_at` columns need migration 0007 and store what history already says. Matching an update to a comment by time is wrong whenever two writes share a second.

### Editing is its own write, guarded by the issue's revision

`EditComment(ctx, id, CommentPatch{Body, IfRevision})` joins the `Comments` interface. It finds the comment, refuses a deleted one or one on a deleted issue, checks `IfRevision` against the issue under the write lock as `UpdateIssue` does, writes nothing for an unchanged body, then updates the body, records `comment_updated` with the body diff and calls `touchIssue`. It copies the lookups of `commentWrite` rather than reusing it, following the store's practice of one self-contained write per operation.

The precondition is the issue's revision because the comment is part of the issue's version; an agent already holds it from `get_todo`. MCP requires it, since an edit replaces text another write set; the HTTP API and the command line leave it optional, as they do for issue patches.

### An update's comment goes through `UpdateIssue`

`IssuePatch` gains `Comment *string`. `UpdateIssue` checks the body with the comment text rule before anything changes and, after `saveIssue` records `issue_updated`, inserts the comment and records `comment_added` in the same transaction, so both land in one changeset. When the patch changes no field but carries a comment, it inserts the comment, records `comment_added` and calls `touchIssue`, which is what `AddComment` does. The insert is written out in `UpdateIssue`, not shared with `AddComment`. The `if_revision` check stays first, so a stale update with a comment stores nothing.

### `source` becomes the MCP entry point

`writing(ctx, reason)` takes the `source` too and records `via` `mcp:<source>` when given. `add_todo` passes the `source` it already stores; `update_todo`, `add_comment` and `update_comment` take it for the entry point only. The MCP layer checks `source` with the store's one-line rule before calling, so a bad one is refused naming `source` rather than the store's `via`.

### The trail is built in the MCP layer from Service reads

`get_todo` with `history: true` calls `GetIssue`, then `History` filtered on `issue_id` with every page (`per_page` -1), then `GetPerson` for each person id in a `waiting_on` or `owed_to` diff that the issue does not already name. `GetPerson` returns deleted people, so only a purged person reads with `name` null. Each changeset maps to one entry as the `mcp` Issue trail requirement says; `comment_updated` changes give `comment_edited` entries from their body diff. Comment bodies come from the issue's comments, which already leave out deleted ones, so a deleted comment's entries drop out by its id.

Building it from the existing `Service` methods means it works the same when the MCP server talks to a remote store over the HTTP client, with no new route or client method.

### Command line shape

`todos comment <id> <text>` stays as it is. `comment` gains subcommands `edit`, `rm`, `restore` and `purge`, which take comment ids; cobra matches a subcommand name before positional arguments, and an issue id is a number, so the two never collide. `--comment` is a flag on `edit` and the status verbs, alongside the existing persistent `--reason`, and each issue named gets the same comment.

### Comment count is a column of every issue read

`issueColumns` gains a subquery counting live comments, so lists and single reads carry it with no extra query. `comments_issue` indexes it.

## Risks / Trade-offs

- [An agent can rewrite the owner's comment with `update_comment`] → The instructions limit it to corrections or the owner asking, and history keeps the old body, so the owner can put it back with one edit.
- [Another session's comment refuses an update as stale] → Intended: the reread shows the new comment before the agent acts.
- [Comment text could reach logs through the new commands and routes] → The command, request and tool logs name records by id only, as the logging spec requires; the new paths follow the existing comment code.
- [The trail costs one `History` read of every changeset for the issue] → Only when asked for; long-lived issues have tens of writes, not thousands.
- [Archiving out of order would drop the someday wording from two `mcp` requirements] → Archive `add-backlog-and-someday` before this change; tasks say so.

## Migration Plan

No schema migration. Deploy by rebuilding and restarting `todos serve`, then reconnect MCP clients so they load the new tool list. Rolling back to the old binary is safe: it reads the same tables, and `comment_updated` changes read as an unknown kind in raw history only.

## Tests

Each behaviour is tested in the layer that owns it, per docs/testing.md.

- **Store** owns the rules: editing (body replaced, time, author and attachment kept, edited time, unchanged edit writes nothing, deleted and empty refused, stale refused), an update's comment (one changeset, stale stores none, comment-only update), attachment and author read back, the count, and the revision rule. `TestIssueRevisions` keeps its comment steps and gains a comment edit step. History's `comment_updated` row is checked where the other change kinds are.
- **HTTP API** owns the wire: the comment patch route, its `if_revision` and `issue_stale` answer, `comment` accepted in an issue patch and refused when adding, and the new response fields. `TestServicesAgree` gains a comment edit and an update with a comment, so the store and the HTTP client answer alike.
- **Command line** owns its commands, flags and output: the comment subcommands, `--comment` on `done` and `edit`, and the comment details in `show`. It does not retest store rules.
- **MCP** owns its tools, arguments, entry point, trail and instructions: `add_comment` and `update_comment` results, `update_todo` with `comment` and `source`, `source` refused on a line break, `history` only when asked, and the trail's entries. The tool list and annotations test gains both tools.
