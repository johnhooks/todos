## Why

`add-mcp-server` lets agents read the list; this change lets them add to it and keep it current, which is what the list is for: any session that hears the owner commit to a follow-up adds it in one call. An agent can hold an issue in its conversation for hours, so a write must not silently replace a change made since the agent read it.

## What Changes

- Four write tools on the MCP server, each recording entry point `mcp` and an optional `reason`, and each answering with the issue as `get_todo` reads it after the write, so the agent always holds the current `updated_at`:
  - `add_todo`: a title, with optional notes, status, priority, who it waits on and is owed to, due and snooze dates, source, parent, project by name, and links, all in one write.
  - `update_todo`: changes the fields it names, clearing a field with null as the HTTP API's patch does. It requires `if_updated_at`, the issue's `updated_at` as the agent read it.
  - `add_link` and `remove_link`: a URL, path or ref on an issue.
- An update can name the updated time it was read at. The store refuses it as `conflict`, naming `if_updated_at`, when the issue has changed since, inside the write's transaction, so nothing changes and no history is written. Any write that moves the issue's updated time counts, comments, labels, links and relations included. The HTTP API's issue patch takes it as `if_updated_at`, and the HTTP client sends it.
- The server's instructions carry the capture rule: when to add an item, to link where it came from, a one-line title saying what to do, `waiting_on` when the next move is someone else's, the session's repository as `source`, checking for an existing item by its link first, and never closing an item unless the owner says so. Any session connected to the server gets the rule; no `CLAUDE.md` entry is needed.
- Project is given by name, since agents know names, not ids. A name the store does not find is refused, naming `project`; a project is never created by a write tool.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp`: `Tools` gains the four write tools and their annotations; `Instructions` gains the capture rule; new requirements for adding, updating, links, write results and entry point.
- `todo-store`: a new requirement for updating from the version read.
- `http-api`: a new requirement for `if_updated_at` on an issue patch.

## Impact

- `internal/store`: `IssuePatch` gains the read time; `UpdateIssue` compares it with the stored updated time inside its transaction.
- `internal/httpapi`: the issue patch body takes `if_updated_at`; the client sends it.
- `internal/mcpserver`: the four tools, their argument reading and the capture rule in the instructions; `New` takes the interfaces for issues, links and projects.
- `README.md`: the write tools and the capture rule. `AGENTS.md`'s rules for agents stay as they are until the list moves into the app.
- No schema change and no new dependency. Depends on `add-mcp-server`.
