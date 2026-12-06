## Why

The issue panel holds an issue whole, notes and comments included, so beside a list it is long and busy, and the issue page is that same panel drawn in the middle of the screen. The two should do different jobs: the panel beside a list is for scanning an issue's properties, and the issue page is where the issue is read in full, with its properties alongside, as Linear splits them.

## What Changes

- **A lighter panel beside the list.** The panel keeps its head and actions, its properties, its links, its parent and its relations, and says how many of its sub-issues are closed. Its notes, its sub-issue list and its comments move to the issue page; in their place a line says what the page holds ("Notes and 2 comments") and links to it, or is absent when the issue has neither.
- **The issue page in two columns.** A main column holds the title as the page's heading, the notes in full, the sub-issues with how many are closed, and the comments, oldest first. Beside it on the right is the same properties panel the list uses, without its Close or the header's toggle. On a narrow screen the properties panel stacks above the main column.
- **Sub-issues on the page.** The sub-issue list belongs to the issue page's main column, as part of the work the issue describes; the panel keeps only the count. Chosen as the default, open to moving into the panel.
- Unchanged: selecting an issue, the remembered selection, the hide toggle, the actions and where they return, the routes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `issue-panel`: what the panel holds (no notes, sub-issue list or comments; a line linking to the page for them), and which of its entries select an issue.
- `issue-page`: the page's two columns, what each holds, and the narrow screen.
- `htmx-extension`: the entries that select an issue, now without the panel's sub-issues.
- `web`: the Today and Backlog page requirements say an issue's notes are on its page, not its panel.

## Impact

- `internal/web`: the panel's body split into a properties part and a main part; the panel's notes-and-comments line; the issue page's layout and its narrow reflow in the stylesheet; the design page's examples; tests in the panel, issue page and Today suites that look for notes, comments or sub-issues in the panel.
- `docs/design-system.md`.
- No change to the store, the routes, the HTTP API, MCP or the command line.
