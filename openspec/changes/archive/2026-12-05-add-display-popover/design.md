## Context

After `add-filter-popover`, each view's header holds a tools row with a search box, chips and a Filter button, its parameters are read against the fields its definition offers, and every link it draws to itself keeps the request's other parameters. The store's issue list sorts by one field, `priority`, `due_on`, `created_at`, `updated_at`, `closed_at`, `title` or `id`, in either direction, with empty values last and ties broken by id; `priority` already breaks its own ties by due date and then creation. Today lists every pick in one read and splits Doing from Next in the handler, so the store's order survives within each part.

## Goals / Non-Goals

**Goals:**
- Ordering as one more table, read by the parser, the popover and the validation, beside the filter fields.
- A Display popover whose shape takes the later sections (visible properties, grouping) without being rebuilt.

**Non-Goals:**
- Grouping and visible properties.
- A second sort key. The store sorts by one field and its own tie-breaks.
- Remembering an ordering across visits; it lives in the URL as filters do.

## Decisions

### Words in the URL, the store's names behind them

`order` takes `priority`, `due`, `created`, `updated`, `title` and `closed`, mapped to the store's `priority`, `due_on`, `created_at`, `updated_at`, `title` and `closed_at`. The URL keeps short words a person can type; the store's names stay inside. `closed` is offered only on Issues, since every other view lists no closed issue and the ordering would be by nothing.

### Each field has its own direction

Priority, due date and title read best ascending; created, updated and closed read best newest first. Each field's row in the table carries that direction, the arrow's name says both directions in words, and a link leaves `dir` out when it is the field's own, and `order` out when it is the view's default, so the plain choice gives the plain URL. `dir` alone reverses the default field, so "Low first" from the default ordering is `?dir=desc`.

### The popover is sections

The Display popover holds labelled rows, as Linear's does, flat like the filter popover and anchored the same way under its button. Ordering is one row: an arrow link that reverses the direction and a field button that opens the list of fields, a popover nested in the Display popover as a filter's submenu is nested in the filter menu, below the button. A field in the list links to its own direction, and the arrow is how the other is reached, so the list stays one column of names and the direction is one control. Visible properties or grouping would be further rows or sections in the same popover, not new buttons.

### Today sorts before it splits

Today's handler passes the sort to its one read and splits the picks into Doing and Next afterwards, as now, so each part is in the chosen order and no second read or in-memory sort is needed.

### Popovers stay open after a choice

A choice swaps in a new header out of band, which removes the open popovers with it. The `todos` extension notes which header popovers were open, and which choice had focus, before the swap, and opens them again with `showPopover({ source })` as soon as the new header is swapped in, so each keeps its button as its anchor; htmx settles about 20 milliseconds later, and opening them there drew a few frames with them closed. htmx focuses the new panel after the swap, so focus goes back to the choice once the swap settles. The server cannot draw a popover open: being open is the browser's state, which markup does not carry, so the header always arrives closed. The browser returns focus on Escape to what had it when a popover opened, so each button is focused just before its popover opens; a nested popover returns none, so a reopened popover also puts focus on its button when it closes with focus inside it or lost. Opening them again rather than leaving the header out of the answer keeps the chips, the marks and the button's dot in step with the list.

### The header's controls are a control high

The search box, chips, Reset and the buttons are `--control-height`, as the old filter form was, and the buttons are drawn as the issue actions: a thin line, a muted icon at three quarters of `--icon-size` that turns to the text colour when pointed at, and a pseudo-element that makes the touch area a row high. The icons are Lucide's, as every icon is; in the text colour on a filled button they read heavier than the issue actions', which is what is matched.

### Links as filters are

The ordering links carry the filter links' boosted attributes with `hx-push-url="true"`, so an ordering is a place in history like a filter. The filter popover's links and chips already keep every other parameter, so they keep `order` and `dir` with no change to them.

## Risks / Trade-offs

- [A non-default ordering is invisible once the popover closes] → the Display button carries a mark while the ordering is not the view's default, and the popover shows the current choice; the mark is a shape, not only colour.
- [An arrow alone does not say what a direction means] → its visually hidden name and title say it in words ("Soonest first; show latest first"), and a field chosen from the list always starts in its own direction.

## Tests

The web package tests this change through its routes over a real store; the store's sorting is already tested in the store and is not tested again.

- `view-display`: Soonest first, Reversed, Closed only on Issues and Bad ordering through the pages as one table; Filters keep the ordering on Backlog's links; Today by due date; Choices per view, Links for an ordering and Reversing a field as text; the inert design example.
- An ordering in a browser is checked by hand with the history restore, beside the filter popover's check.
