## Why

Most items on the list are the start of a conversation with an agent: a review to finish, a thread to answer, a ticket to chase. Today the owner has to rebuild that context by hand, or ask the agent to call `get_todo`, which needs the todos MCP server connected and the id remembered. One click on a small icon that puts the item's whole structured content on the clipboard starts the discussion in any agent thread.

## What Changes

- A new plain-text rendering of one issue and everything connected to it: fields, notes, labels, people, links with their last known state, parent, sub-issues, relations and comments, ending with the issue's id and revision so an agent that has the todos tools can reread or update it.
- `GET /issues/{id}/context` serves that text.
- Each issue on a work page gets a small actions area at the end of its row, holding one icon action for now: copy context. With script the icon copies the text and shows a check; without script it is a link to the same text. Later row actions can join the area; none is added here.
- **BREAKING (policy):** pages may now run one script from the server itself. The Content-Security-Policy changes from forbidding scripts to allowing only `script-src 'self'` and `connect-src 'self'` (the script fetches the text), and the one script is `/assets/copy.js`. Experiments stay script-free.

Not included: the content of linked pull requests, tickets or threads (an agent fetches those from the links; inlining them goes stale), the history trail, a command line or MCP form of the same text, and any move to a single-page app.

## Capabilities

### New Capabilities
- `issue-context`: the text an issue's context copy holds, and the route that serves it.

### Modified Capabilities
- `web`: the Content-Security-Policy allows a script from the server, and an issue on a work page carries an actions area with the copy-context icon.

## Impact

- `internal/web`: a context route and renderer, two icons (copy and check) in `atom_icons.templ`, an actions area in `molecule_issue.templ`, a stylesheet rule, `assets/copy.js`, the page policy in `web.go`, and an experiment page for the row's placement.
- `docs/design-system.md` (the control and the script rule) and `/design`.
- No store, HTTP API, MCP or schema change.
