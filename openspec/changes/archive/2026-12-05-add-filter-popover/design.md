## Context

After `add-views-sidebar`, each view is a definition in `internal/web` holding its locked filters, default filters and order, and `workList` reads `q`, `project`, `person` and `page` for Backlog, Someday and Issues. Today reads no parameters. The store's issue list already takes every filter this change needs: `status`, `priority`, `project_id` and `labels` accept `is_any`; `person` and `blocked` accept only `is`; `due_on` takes the date operators and `is` null. Filters in a view always combine with AND. The priority and status menus are native popovers anchored by CSS (`docs/design-system.md`), and the pick forms are the pattern for a boosted control that swaps the list panel. The htmx config keeps no history cache (`historyCacheSize` 0) and does not send a history restore as an htmx request.

## Goals / Non-Goals

**Goals:**
- One table of fields that the parser, the popover, the chips and the validation all read, so a field added later is one row.
- Filters as plain links: the popover works without script, and with script it is the pick forms' swap with the address pushed.

**Non-Goals:**
- "Is not", "is all" and date ranges typed by hand; saved views; filters on the HTTP API or MCP, which already take views.
- Typeahead inside a long submenu. Person lists everyone not deleted; a search box in the submenu needs script.
- A store change for "any of these people". The field takes one person until the store's `person` filter takes `is_any`.

## Decisions

### A table of fields in the web package

Each field is a row: its parameter, its name on the page, whether it takes many values or one, how its values are listed (fixed words, projects, people or labels), and how a value list becomes store filters. Status, priority, project and label become one `is_any` filter; person one `is`; blocked one `is`; due one or two date filters on the server's day (`overdue`: `due_on` before today; `today`: on today; `week`: after or on today and before or on six days later; `none`: `is` null). A view's definition lists the parameters it offers, in the table's order. The parser reads only those, rejects the rest with `errs.Field` naming the parameter, and hands the result through `refuse` as every page refusal is.

*Why "within seven days" and not "this week":* a calendar week needs a first day; seven days from today needs nothing to be decided and still reads as "soon".

### `all` removes a default

A field on which the view has a default filter accepts `all`, meaning no filter on that field, and nothing else beside it. Only Issues has a default, on status. A chip's remove link drops the parameter, except for a defaulted field, where it sets `all`; Reset drops every filter and the search. So "x" always means "no restriction on this field" and Reset always means "the view as defined".

### Links built from the current filters

Every value link, chip link and the Reset link is built from the request's parameters: toggle or set one value, drop `page`, keep everything else (`q` and, once `add-display-popover` adds them, the display parameters), encode with sorted keys; Reset drops the filter parameters and `q`. The same request therefore always draws the same links, which the tests can compare as text. The search box is a GET form in the header carrying the other parameters as hidden inputs, so searching keeps them.

### A header above the panel, refreshed out of band

The view's name, and Today's day, move from the panel's bar to a header above the panel, whose header bar lines up with the menu's; under it a tools row holds the search box, the chips and Reset on the left and the Filter button on the right, and stays even when empty, so the controls do not jump when a filter is set. The panel keeps the count, the rows and the paging. Every swap still targets the panel; each fragment adds the header after it with `hx-swap-oob="true"`, as it already adds the status region and the modal dock, so a pick that empties a filter's matches, or a filter itself, leaves the chips and marks true. A full page draws the header in place.

*Alternative: swap a container holding the header and the panel.* Every boosted form and the confirm target the panel today; widening the target would touch each of them, and the out-of-band header needs none to change.

### Nested native popovers

The Filter button opens a popover of fields; each field is a button that opens a second popover, the submenu, nested in the first so that opening it keeps the first open, as auto popovers do when the invoker sits inside the open one. The submenu is anchored to the right of its field row and below it where there is no room, with the anchor rules the priority menu uses. No script opens, closes or places them.

### Boosted links that push the address

The value, chip and Reset links carry the pick forms' attributes with `hx-push-url="true"`: the list panel is swapped as for a pick, but the address follows, since a filter is a place and not an action. Because the popover sits inside the panel, the swap closes it; choosing a second value means opening it again. Back with no history cache misses, htmx fetches the address without `HX-Request`, gets the full page and restores it. This is a new boosted part and is recorded in `docs/design-system.md`.

*Alternative: keep the popover open by swapping only the rows.* The chips, the count and the popover's marks would then be stale until the next full load; one swap of the whole panel keeps them true.

### Today reads the same parameters

Today's definition offers status (open, doing, waiting) and every other field, and its handler builds its filters with the same parser, its locked `today` filter added, then splits Doing and Next as now. It rejects `page`. Today now loads projects, people and labels for its submenus, as the paged views already load projects and people for their selects.

### Values split after unescaping

A browser's GET form sends a comma escaped, so the search box's hidden `priority=urgent,high` arrives as `urgent%2Chigh`. The parser therefore unescapes a value and then splits it on commas, and links write commas plain. A label whose name holds a comma cannot be filtered on; every label so far is one word.

### The scroll stays where it was

htmx focuses the swapped panel's `autofocus` without `preventScroll`, and a panel taller than the window is scrolled up to its top, taking the header off screen. The `todos` extension notes the scroll before a swap and, on `htmx:afterSwap`, gives the new panel a one-time focus listener that puts it back; the browser sends focus after its focus scroll in the same task, so nothing is painted in between. The listener is the panel's, added from the extension's `onEvent`, so no behaviour sits in a listener on `document`. htmx still moves the focus, so no script of ours does.

## Risks / Trade-offs

- [Back after a filter shows the wrong list because htmx restores history unlike a full load] → checked in a browser against a scratch database; if the restore misbehaves, `refreshOnHistoryMiss` makes Back a full load.
- [A long Person submenu at 360 CSS pixels] → the submenu scrolls within the viewport's height and opens below its row at narrow widths; checked on `/design`.
- [Links with many values grow long] → the limits of the store's views apply, and the parser rejects more values than a field has.
- [Single-value Person surprises after Linear's multi-select] → choosing another person replaces the chip, and the submenu marks the one in effect.

## Tests

The web package tests this change through its routes over a real store; the store's filters are already tested in the store and are not tested again here.

- `view-filters`: the parser's accepted and rejected inputs as one table through the pages (Several fields, One person, Not offered here, Bad values, A filter that matches nothing); Closed issues on Issues and Status chosen on Issues; the popover's fields per view and the links in a submenu as text (A value toggles, One value replaces another, Every person); chips and their links (Chips on Backlog, The default chip on Issues, No locked chips); Doing only on Today; the inert design examples.
- `web`: the filtering and paging tests keep their scenarios with the selects replaced by chips and the search box; Searching keeps the filters is added.
- A filter in a browser is checked by hand, with the history restore, as `add-swap-resilience` checked focus.
