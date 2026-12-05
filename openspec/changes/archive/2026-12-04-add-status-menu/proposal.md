## Why

The web pages can pick, unpick and re-prioritise an issue but cannot finish one: nothing sets an issue to done or dropped, and nothing stops a doing issue except the command line, because a doing issue cannot be unpicked until it is set to another status. Statuses are also invisible on a row. A status control on every row closes the loop between picking an issue and finishing it, and it is the first real use of the server-rendered confirm dialog from `add-modal-swap`.

## What Changes

- Add `POST /issues/{id}/status`, which sets an issue's status to one of open, doing, someday, done or dropped, with an optional comment recorded in the same write. Waiting is refused here; it needs a person and gets its own dialog later.
- Add `GET /issues/{id}/confirm`, which answers the confirm dialog for marking an issue done or dropped, filled in with that issue's title and routes.
- Add a status button to every live row, after the priority button: a circle glyph, empty for open, half filled for doing, with a pause for waiting and dashed for someday, with the status named for assistive technology. It opens a native popover menu like the priority menu.
- The menu lists Open, Doing, Someday, Done and Dropped, the current status marked by a dashed edge and `aria-current`. Open, Doing and Someday post at once and update the list in place. Done and Dropped load the confirm dialog, with an optional comment, into the page's modal dock. Someday is offered on every row; the store clears a pick when an issue becomes someday.
- The glyphs for open, waiting and someday are muted, and the doing glyph takes a new colour role, a purple from the project colours' lavender, defined in light and dark. Colour only reinforces the shape.
- The list panels carry an `id` so a dialog's form, which sits outside the panel, can target it. The confirm form gains the pick forms' `hx-sync` that `add-modal-swap` left to this change.
- The design page and experiments draw made-up rows with the glyph and no button, so a made-up issue cannot write.

Not included: setting waiting, which needs the waiting dialog and a Backlog status filter that includes waiting; the Logbook and reopening a done or dropped issue; snoozing; keyboard shortcuts; the older specs' "without script" wording. Script is required for done and dropped, as decided for dialogs; Open, Doing and Someday are plain forms that also post without script.

## Capabilities

### New Capabilities
- `status-actions`: the status and confirm routes, the status glyph and menu on rows, and the in-place update.

### Modified Capabilities
- `web`: the allowance for `hx-` attributes on a work page now also covers the status forms and the menu's two buttons that load a confirm.

## Impact

- `internal/web`: `status.go`, `molecule_status.templ`, `atom_icons.templ` (the circle glyphs), `experiment_status.templ`, `molecule_issue.templ`, `organism_confirm.templ` (the sync), the panels (an `id`), `design.go`, `site.css` (the glyph, the menu, a colour role), `web.go`, tests.
- `docs/design-system.md`, `docs/roadmap.md`.
- No store, HTTP API, MCP, CSP, schema or htmx change. The route uses the store's existing update, with entry point `web`.
- Builds on `add-priority-popover` (the popover and in-place swap), `add-htmx-extension` and `add-modal-swap` (the dock, the swap style and the confirm part), all archived.
