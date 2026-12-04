## Why

Labels exist in the store, the command line and the HTTP API, and `list_todos` filters on them, but an agent reaching the list through MCP cannot read the label names, put a label on an issue or take one off. A session asked to tag a set of issues has to fall back to editing titles, which is visible but is not a label. Setting a label should also be possible in the write that creates or changes the issue, with the same guard as every other field.

## What Changes

- Three MCP tools: `list_labels` (every label with the number of open, doing and waiting issues carrying it, as `todos labels` shows), `add_label` and `remove_label` (one label on one issue, mirroring `add_link` and `remove_link`, and like them without `if_revision`).
- `add_todo` takes `labels`, a list of names, stored in the same write as the issue.
- `update_todo` takes `add_labels` and `remove_labels`, applied in the same write as the field changes and guarded by the `if_revision` it already requires. One call changes the fields and the labels together, or nothing.
- The store's issue add and issue patch carry the label lists, so the one write holds the issue change, the label changes and an optional comment, in one changeset and one revision step. The existing single-label `AddLabel` and `RemoveLabel` and the new path share one in-transaction implementation; there is no second path.
- The HTTP API carries the lists (`labels` when adding an issue; `add_labels` and `remove_labels` when patching), so `todos mcp` works the same against a server. The command line is unchanged.
- Errors name the label and the argument: a malformed name is refused as invalid naming `labels`, `add_labels` or `remove_labels` with the label in the message; removing a label that does not exist is `label_not_found` naming it. A name in both lists is refused. A bad name changes nothing.
- `get_todo` with `history` shows label changes in the trail, which now drops a write that only touched labels.
- Tool descriptions and the README say how labels work: created on first use, so a typo makes a new label and `list_labels` comes first; case folded in any script (accents are not stripped) with the first spelling kept; a name is one line with no length limit.

Not in this change: a replace-all `labels` argument on `update_todo`, a limit on how many labels one call takes, `todos add --label` or other command line changes, web pages, deleting or renaming a label, and any change to the live database.

## Capabilities

### New Capabilities

None. Extend existing capabilities.

### Modified Capabilities

- `labels`: labels set in the same write as an issue is added or updated: atomic, one changeset, one revision step, names checked with the label named in the error.
- `mcp`: the three label tools, `labels` on `add_todo`, `add_labels` and `remove_labels` on `update_todo`, and label entries in the issue trail.
- `http-api`: label lists in issue add and patch bodies.

## Impact

- `internal/store`: `NewIssue` and `IssuePatch` gain label lists; `labels.go` splits its in-transaction work into helpers the issue writes call.
- `internal/httpapi`: request decoding and the client for the new body keys.
- `internal/mcpserver`: three tools, new arguments, the trail, the `Service` interface gains `store.Labels`, and the instructions are untouched.
- README and the tool descriptions. No migration: the tables and change kinds already exist.
- Depends on `add-comments`, whose `mcp` deltas for Tools, Updating an issue and Issue trail this change is written over. Archive `add-comments` first.
- The running MCP server is a per-session process started from the repo's binary, so sessions begun before a rebuild keep the old tool list. After `make build`, reconnect with `/mcp` or start a new session.
