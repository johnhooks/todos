## Why

The MCP server comes next, and its tools need a Worker that does everything the store does: `add_todo` takes links, `list_todos` filters by link and shows what blocks what, `get_todo` shows links and relations, and an agent that files a wrong item needs to delete it. The Worker has ported about half of the Go store. Finishing it in one change means the MCP work only adds tools, over a store that already matches the specs.

## What Changes

- **Links**, as `issue-links` describes: a URL or path is parsed into a kind and a canonical ref; links are added and removed on live issues, and given with a new issue in the same write; issue reads list them; the issue list's `link` filter matches as removing does.
- **Relations**, as `issue-relations` describes: `blocks`, `related` and `duplicate`, with the self, one-per-pair, duplicate-chain and blocking-loop rules, including loops through deleted issues; marking a duplicate drops it; blocked issues are derived, every listed issue carries `blocked_by`, the list takes the `blocked` field, and an issue's detail lists its relations from its own side.
- **Delete, restore and purge**, as `todo-store` and `projects` describe, for issues (with their sub-issues, restored only with the ones that went with them), comments and projects; purging erases history as `history` requires.
- **Projects**: getting a project by id with its issue counts, finding one by name ignoring case, deleted or not, and updating one, with the name, status and closed-time rules.
- **Issues**: moving an issue to another parent, or to none, with the rule that an issue cannot become its own ancestor.
- **Labels**: listing every label with its count of open and waiting live issues, ordered by name.
- A `HOME` setting naming the owner's home directory, so a `~/` path link becomes an absolute path as in Go; with no setting, a `~/` path is refused.
- The Workspace RPC methods and HTTP routes for all of the above. **BREAKING** for the Worker's own API only: `PATCH /api/issues/:id` now accepts `parent_id`, which it refused before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `worker`: its ported writes and reads now cover every write and read of `todo-store`, `issue-links`, `issue-relations`, `projects`, `labels` and `history`; the issue list gains `link` and `blocked` and listed issues carry `blocked_by`; finding a project by name ignores ASCII case only; `~/` paths resolve under the `HOME` setting; the HTTP API gains the routes for links, relations, deleting, restoring and purging, projects and labels. "Issue fields not yet available" is removed.

The Go specs do not change: they are the contract the port meets.

## Impact

- New Worker packages `link` and `relation`, each in the usual layers, with the link parser ported from `internal/links`.
- `issue`, `comment`, `project` and `label`: delete, restore and purge commands, project reads and updates, parent moves, the label list.
- `history`: erasing a purged record's changes and pruning empty changesets.
- Readers: links and relations in issue details, `blocked_by` in list items, the `link` and `blocked` view fields.
- `workspace` and `http`: the RPC methods and routes; `README.md` lists the routes.
- `wrangler.jsonc`: a `HOME` variable, unset by default; generated types updated.
- No schema change: every table and column already exists. No new dependencies.
