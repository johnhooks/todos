## Why

The issue panel keeps the selected issue in the view's address (`?issue=7`), so every link, form and action return on the page carries it and goes stale the moment another issue is chosen. Opening an issue therefore redraws the list and header with the panel, a 409 KB answer that takes about 85 ms to show, with nothing on screen in between, and each choice adds a history entry. Choosing an issue is not view state: the view is what is listed and how, and a single issue is better shared by an address of its own.

## What Changes

- **Selection on the page, not in the address.** Choosing a row's title, or a parent, sub-issue or relation in the panel, loads that issue's panel alone from `GET /issues/{id}/panel`; the address, the history, the list and the header stay as they were. The `todos` extension moves the selected row's mark when the title is chosen, before the answer, and puts it back if the request fails; the panel fades if its answer is slow.
- **Kept across list swaps.** The extension names the selected issue in a request header on every list request, so a pick, a status or priority change, a filter or an action taken in the panel redraws the panel on the same issue and marks the same row.
- **Remembered per view.** Choosing an issue saves it as that view's selection, a preference beside the view's state but never in its address; a page load of the view shows it, even once it has left the list, and the list's first issue when it no longer exists.
- **BREAKING: no `issue` parameter.** The views stop reading `issue`; their links stop carrying it, the action returns stop naming it, and the panel's answer stops redrawing the list and header. Close only hides the panel.
- **An issue page.** `GET /issues/{id}` shows one issue whole in the shell, with its actions, which return to it: the address to share for a single issue. A row's title links to it, so a page without script still opens an issue, and the panel holds an Open link to it.
- **Returns accept the issue page.** An action's `next` may name `/issues` or an issue page as well as Today, Backlog and Someday.

## Capabilities

### New Capabilities

- `issue-page`: the page for one issue, its address, what it shows, its actions and where they return.

### Modified Capabilities

- `issue-panel`: which issue the panel holds (the selected one, remembered per view), how an issue is chosen and the panel's own route, the panel updating without the list, hiding without dropping an address parameter, and the narrow screen's selected panel.
- `htmx-extension`: moving the selected row's mark on choosing, and naming the selected issue on list requests.
- `pick-actions`: the addresses an action's `next` may name, which status and priority actions share.

## Impact

- `internal/web`: the filter parser and its links lose `issue`; a panel route and an issue page route; the views read the selected issue from the request header or the view's saved selection; the row's title link and the panel's links; the panel's Open link; the issue page's template; `returnPath`; the extension; the stylesheet's slow-answer fade; the design page; tests across the panel, pick, status and htmx suites.
- The store gains no table: the selection is a preference in the table `add-view-preferences` added, keyed per view. No change to the HTTP API, MCP or the command line.
- `docs/design-system.md` and `docs/roadmap.md`.
- Depends on `add-issue-panel` and `add-view-preferences`; independent of `add-grouping`.
