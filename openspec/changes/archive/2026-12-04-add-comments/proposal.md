## Why

Agents keep the list in step with Linear and GitHub, but the only place to record what happened is `notes`. Notes are replace-only, so an agent adding "PR merged" must rewrite text the owner wrote and can clobber it. The store already keeps comments and a full history of every write, but an agent cannot add a comment, nobody can attach context to a change or edit a comment, deleting one needs a raw HTTP call, and history cannot be read back as a trail.

## What Changes

- Comments become editable. An edit replaces the body, keeps the time, author and attachment, sets an edited time and is recorded in history with the old and new body.
- Comments stay part of the issue's version: adding, editing, deleting, restoring or purging one advances the issue's revision, as today for everything but editing.
- An issue update can carry a comment, stored in the same write as the field changes and attached to that change; a comment added on its own is free. Reading an issue returns every comment oldest first with its author (the write's entry point), edited time and, when attached, the change it explains.
- Command line: `todos comment edit`, `rm`, `restore` and `purge` by comment id, and `--comment` on `edit`, `start`, `done`, `drop`, `reopen` and `wait`. `todos show` prints each comment's id, author, attached reason and an edited mark.
- HTTP API: `PATCH /api/comments/{id}` with `body` and optional `if_revision` (the issue's), and `comment` on an issue patch. Delete, restore and purge routes already exist.
- MCP: `add_comment` (no precondition), `update_comment` (guarded by the issue's revision), and `comment` and `source` on `update_todo`. No delete, restore or purge, to keep the tool list small.
- An MCP write given a `source` records its entry point as `mcp:<source>`, so a comment or change shows which session made it.
- `get_todo` takes `history: true` and adds a trail: the issue's writes oldest first, with time, entry point, reason, changed fields (people by name), comments and comment edits.
- Issue records carry `comment_count`.
- MCP instructions tell agents to record events with `add_comment`, attach a comment to a status change, correct comments only when needed, and leave notes alone.

Not in this change: a `commented_at` filter (`updated_at` already answers "changed since"), a trail on the command line or web page, recording link state on refresh, threading, reactions, mentions and notifications.

## Capabilities

### New Capabilities

None. Extend existing capabilities.

### Modified Capabilities

- `todo-store`: comment editing; an update may carry a comment attached to its change; comment edits advance the issue revision; reading an issue returns each comment's author, edited time and attached change, and every issue its comment count.
- `history`: the `comment_updated` change kind.
- `cli`: comment subcommands, `--comment` on edits and status changes, comment details in `show`.
- `http-api`: the comment patch route and its revision precondition, `comment` in an issue patch, and the new response fields.
- `mcp`: `add_comment`, `update_comment`, `comment` and `source` on `update_todo`, `history` on `get_todo`, `mcp:<source>` entry points, the tool list and the instructions.

## Impact

- Store: `EditComment`; `IssuePatch.Comment`; the comments read joins each comment to its history for author, attachment and edited time; issue columns gain a comment count. No migration: the link between a comment and its change is the existing `changes.comment_id` row.
- Command line commands and output; HTTP routes, decoder, client and JSON; MCP tools, schemas, descriptions and instructions.
- Agents need the rebuilt server and a refreshed tool list to see the new tools.
