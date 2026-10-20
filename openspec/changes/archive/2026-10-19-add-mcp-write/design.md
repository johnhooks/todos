## Context

See proposal.md for why, and the specs for the behaviour. This change builds on `add-mcp-server`: `internal/mcpserver` with its strict argument reader, results written by the HTTP API's encoders, errors as tool results, and the tool log. `store.UpdateIssue` loads the live issue inside its write transaction, applies the patch, and writes nothing when nothing changed. Comment, label, link and relation writes move the issue's `updated_at` through `touchIssue`. Timestamps are stored in UTC to the second. The HTTP API's patch body uses an `optional[T]` that tells absent, null and a value apart.

## Goals / Non-Goals

**Goals:**
- The four write tools in the `mcp` spec, usable from any connected Claude session.
- A stale update refused by the store, for every entry point that gives a read time.

**Non-Goals:**
- Tools for comments, labels, relations, projects, deleting or purging. Added later if daily use shows agents need them.
- A read-time check on link writes, or on `todos edit`. Links only add or remove one row; the command line acts on what the person sees at that moment.
- Link refresh: `add-link-refresh`.

## Decisions

### The read time is checked in the store

`IssuePatch` gains `IfUpdatedAt *time.Time`. `UpdateIssue` reads the issue's stored `updated_at` in the same transaction as the write and, when the read time is set and differs once both are in UTC to the second, returns `&errs.Error{Code: errs.CodeConflict, Field: "if_updated_at", ...}`, safe, with a message saying the issue changed since and to read it again. The check comes before the patch is applied, so a stale patch that would change nothing is still refused.

Only the transaction can tie the comparison to the write, and keeping it in the store makes it one rule for MCP, the HTTP API and anything later, as every other rule is.

Alternatives: checking in MCP, which the owner turned down because it would be the one rule outside the store; a version column, which is exact where `updated_at` is to the second, but needs a schema change and a field in every issue's JSON for a gap one owner will not hit.

### Required in MCP, optional elsewhere

`update_todo` requires `if_updated_at`; the store and the HTTP API take it as optional. Agents are the callers that hold an issue for hours, and an optional argument is the one they would skip. `list_todos` items and every write result carry `updated_at`, so the requirement costs no extra call when the agent read the issue in a list.

### Every write answers with the issue as `get_todo` reads it

After the write, the tool calls `GetIssue` and answers with the HTTP API's encoding of it. A link write moves `updated_at`, so an agent that adds a link and then updates the issue needs the new time; answering with the link alone, as the HTTP API does, would make that update a conflict. A write landing between ours and the read shows in the answer, and the agent's next read time is then of a version it was shown.

### Project by name

`add_todo` and `update_todo` take `project` as a name and look it up with `ProjectByName` before the write. A miss becomes `not_found` naming `project`. A project removed between the lookup and the write is refused by the store's own check on the id. Agents know a project's name from the conversation, not its id, and there is no project tool to look one up.

Alternative: `project_id`, as the HTTP API takes. It would need a project listing tool first.

### The capture rule lives in the server's instructions

The rule is part of the instructions string the server sends on `initialize`, written next to the tools in `internal/mcpserver`. Claude Code and claude.ai put a connected server's instructions in the model's context, so every session that can call `add_todo` gets the rule with it, on any device, and the rule names the tools as they are. The instructions are kept short, under 2 KB, since they reach every session.

Alternative: a section in the owner's global `CLAUDE.md`. It reaches only Claude Code on one machine and drifts from the tools. `AGENTS.md` keeps its rules for this repository while the list is still `tmp/TODO.md`.

### Arguments

The write tools use the reader from `add-mcp-server`. Patch arguments use an optional type like the HTTP API's, telling absent, null and a value apart, written again in `internal/mcpserver` rather than exported from `httpapi`, as each package words its own refusals. The reader refuses null for every argument but an optional one, through an unmarshaler passed to `encoding/json/v2`, since null otherwise reads as the zero value, as if left out; so each tool refuses null the same way without a check per field. `mcpserver.New` takes a `Service` interface of its own embedding `store.Issues`, `store.Links` and `store.Projects`, the pieces it uses.

## Tests

Following `docs/testing.md`, each behaviour is tested in the layer that owns it:

- `internal/store`: the read-time check, with the Changed since it was read and Unchanged since it was read scenarios. The offset case is the store's, since it does the comparison.
- `internal/httpapi`: what the API adds, the `if_updated_at` key, 409 and the refusal of a bad value. `TestServicesAgree` gains one step, a stale update, which proves the client sends the read time and reads the conflict back as the store gives it.
- `internal/mcpserver`: what MCP adds: each tool's arguments and their refusals, every accepted call checked against the tool's advertised schema with `jsonschema-go` (already in the module through the SDK), so a client that validates first is never refused what the tool takes, the read time required and passed through, project by name, the issue answered after each write, entry point `mcp` with the reason, the annotations and the capture rule. Store rules, link parsing and the details of the time comparison are not tested again.

## Risks / Trade-offs

- [Two writes within the same second look like one version] → One owner and agents that write seconds apart at the fastest; a version column can replace the timestamp later, with the argument kept or renamed in a spec change.
- [A comment or label added since the read refuses an update that touched other fields] → The instructions tell the agent to read the issue again and retry; it costs one call, and the agent sees what changed.
- [Agents add duplicates or close items they should not] → The capture rule says to look for an item by its link first and never to close one unprompted; history records every write with entry point `mcp`, so a bad write can be found and reverted by hand.
- [A long rule crowds every session's context] → The 2 KB limit on the instructions.

## Migration Plan

None for data. The HTTP API gains an optional key, so a client built before this change still works. Merging needs `add-mcp-server` archived first, since this change's `mcp` delta modifies that spec. Reverting is reverting the commit.
