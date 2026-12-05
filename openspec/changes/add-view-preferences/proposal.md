## Why

A view's whole state is its address after `add-display-properties`: filters, search, ordering, toggles and properties. But the menu, a bookmark or a typed address opens the plain view, so a Backlog set up for triage has to be set up again on every visit. A view should open the way it was last left, while a link someone follows still shows exactly what it names.

## What Changes

- **Preferences.** The store keeps preferences, starting with one per view: the view's state as it was last chosen on the page, as the query of its address without its search or page.
- **Saved by choosing.** A filter, chip, Reset, ordering, toggle or property chosen on the page, which arrives as a request htmx made, saves that view's state. Reset and choosing the defaults save the defaults.
- **Restored from a plain address.** A page load of a view with no query at all redirects to the view's saved state, so the address bar shows what is listed and Back works. Nothing saved, or the defaults saved, shows the plain view.
- **A link does not change it.** A page load with a query (a shared link, a bookmark with filters, Back) shows exactly that state and saves nothing; the next plain visit brings the saved state back.
- A saved state that no longer reads (a property or value since removed) is dropped and the plain view shown.
- Without script nothing on the page saves; the plain address still restores what was saved with script.

## Capabilities

### New Capabilities

- `view-preferences`: what a view's preference holds, when a view's state is saved, when a plain address restores it, and how a saved state that no longer reads is handled.

### Modified Capabilities

- `todo-store`: a preferences table and the reads and writes the pages use, outside the history and revisions issues keep.

## Impact

- `internal/store`: a migration adding a `preferences` table, and a `Preferences` interface with a read and a write, implemented by `*Store`. It is not part of `store.Service`, so the HTTP API, its client, MCP and the command line are unchanged.
- `internal/web`: the pages take `Preferences` beside the service; the view handlers save on a request htmx made and redirect a plain page load; `todos serve` passes the store for both.
- Depends on `add-display-properties`, so the saved address holds a view's whole state.
