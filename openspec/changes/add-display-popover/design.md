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

Priority, due date and title read best ascending; created, updated and closed read best newest first. Each field's row in the table carries that direction, the popover names both directions in words, and a link leaves `dir` out when it is the field's own, and `order` out when it is the view's default, so the plain choice gives the plain URL. `dir` alone reverses the default field, so "Low first" from the default ordering is `?dir=desc`.

### The popover is sections

The Display popover holds one section, Ordering, a heading and its links, flat like the filter popover and anchored the same way under its button. Visible properties or grouping would be further sections in the same popover, not new buttons.

### Today sorts before it splits

Today's handler passes the sort to its one read and splits the picks into Doing and Next afterwards, as now, so each part is in the chosen order and no second read or in-memory sort is needed.

### Links as filters are

The ordering links carry the filter links' boosted attributes with `hx-push-url="true"`, so an ordering is a place in history like a filter. The filter popover's links and chips already keep every other parameter, so they keep `order` and `dir` with no change to them.

## Risks / Trade-offs

- [A non-default ordering is invisible once the popover closes] → the Display button carries a mark while the ordering is not the view's default, and the popover shows the current choice; the mark is a shape, not only colour.
- [Two directions per field make a long list at 360 CSS pixels] → each field is one row with its two directions side by side; checked on `/design` in the experiment.

## Tests

The web package tests this change through its routes over a real store; the store's sorting is already tested in the store and is not tested again.

- `view-display`: Soonest first, Reversed, Closed only on Issues and Bad ordering through the pages as one table; Filters keep the ordering on Backlog's links; Today by due date; Choices per view and Links for an ordering as text; the inert design example.
- An ordering in a browser is checked by hand with the history restore, beside the filter popover's check.
