## Why

An issue's priority can only be changed from the command line, the HTTP API or an agent; the pages show it and cannot change it. The priority badge is the first thing on every row and is where an owner expects to change it. The pages already have the machinery for a write that updates a list in place (`pick-actions`), so this adds the second such write and the pages' first popover.

A priority change moves a row. Backlog, Someday and Today are sorted by priority first, so a changed issue lands somewhere else in the list, and once the lists gain more filtering and sorting it may leave the list or move a page. The change therefore swaps the whole list panel, as the server renders it, and never edits the row in place; the server stays the one place that decides what the list shows.

## What Changes

- On Today, Backlog and Someday the priority badge at the start of a row becomes a button that opens a popover under it. The popover lists the five priorities, each as its existing icon with a visible name (No priority, Urgent, High, Medium, Low), the current one marked.
- Choosing one posts to a new `POST /issues/{id}/priority` with the priority and the page's own `next`, answered by a 303 back, like pick and unpick. With script the form is boosted: the list panel is swapped in place, with the same disabled button, synchronisation, focus and announcement, and failure notice as the pick forms.
- The popover is the platform's: the `popover` attribute and a `popovertarget` button, so it opens, light-dismisses, closes on Escape and returns focus with no script of ours, and the choices are plain form posts without script.
- The write goes through the store's own update of the issue's priority, so its rules apply unchanged, and records the entry point `web`.
- The priority menu is a new part, tried first as an experiment, drawn flat like the rest: a thin line, the view's background, no shadow or motion, colour roles, the current choice marked by a thin dashed edge and by name, never alert red. It is added to the design page and `docs/design-system.md`.
- The design page and experiments keep drawing a row's priority as it is now, not a button, so a made-up issue can never change a real one; the menu itself is drawn once, in the flow, with disabled choices.

Not included: changing any other field, sorting or filtering by priority from the pages, arrow-key navigation within the menu, keyboard shortcuts, bulk changes, anything for closed or deleted issues (the lists do not show them), React islands.

## Capabilities

### New Capabilities
- `priority-actions`: the priority route, the button and menu on a row, and the in-place update.

### Modified Capabilities
- `web`: a row's priority badge is a button on the work pages; the design page draws the menu; the only `hx-` elements are the pick, unpick and priority forms.
- `pick-actions`: the boosted-forms scenario no longer claims no other element carries an `hx-` attribute.

## Impact

- `internal/web`: a `priority.go` handler and route, `issue` and the priority atom in templ, a `priorityMenu` component, styles in `site.css`, an experiment, `design.go` and the design page, a data attribute-free reuse of the existing `issue__form` class so `swap.js` is unchanged.
- `docs/design-system.md`, `docs/roadmap.md`, the README's web paragraph.
- No store, HTTP API, MCP, CSP or schema change; the page policy is unchanged and no new script is added.
- Assumption: "status icons" in the request means the priority icons; no status change is included.
