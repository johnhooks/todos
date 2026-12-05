## Why

Today, Backlog and Someday are already views in all but name: each is a fixed set of filters, a default order and a way of drawing rows. Naming them as views, with filters that are locked, gives the filter and display popovers that follow one model to build on, and adds what the three pages leave out: a view of all live work, where a waiting issue that is not picked can be found.

## What Changes

- **Views.** A view is a named list of issues: its locked filters, which define it and which nothing on the page can remove; its default filters, which apply until the page's controls remove them (none can yet); and its default order. Today, Backlog and Someday become views defined this way in code, with the membership, order and grouping they have now.
- **Issues view.** `GET /issues` lists live work with nothing locked: open, doing, waiting and someday issues, snoozed or not, by default, with done and dropped left out by a default filter. Deleted issues are never listed. It pages at 30 like Backlog, in the store's default order, and takes the same `q`, `project`, `person` and `page` parameters until the filter popover replaces them. Rows offer the actions their issue's state allows, as on every page.
- **Sidebar.** The menu's section is "Views" and lists Today, Backlog, Someday and Issues, with the current view identified. It stays query-free: no counts.
- Unchanged: the three pages' routes, membership, paging, rows, actions and fragments; root still redirects to Today.

## Capabilities

### New Capabilities

- `views`: what a view is (locked filters, default filters, default order), the four views and their membership, and that a page's filters only narrow a view.

### Modified Capabilities

- `web`: work-list navigation and the application shell list four views under "Views"; filtering and paging, the list fragments and the shell's guarantees cover Issues as well as Backlog and Someday.

## Impact

- `internal/web`: a view definition for each view; `work_lists.go` reads a view's locked and default filters from its definition instead of from the path; a `GET /issues` route and its fragment; the shell menu and the narrow navigation; the design page's shell and work-list examples.
- No change to the store, the HTTP API, MCP or the command line. No migration.
- Changes `add-filter-popover` and `add-display-popover` build on the view definitions this change adds.
