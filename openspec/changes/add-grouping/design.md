## Context

After `add-display-properties`, the Display popover has sections (Ordering, the toggles, Display properties) and a Reset, and a view's whole state is its address, read by `parseFilters` with `display.go`'s tables. Backlog and Someday read one page of 30 from the store and then each issue whole (`GetIssue`) to draw its row; Today reads every pick and splits them into Doing and Next in the handler, keeping the store's order in each (`todayGroup`). The store sorts by one field and filters `closed_at` by day (`on`); closing an issue clears its pick, so nothing on Today shows what was finished.

## Goals / Non-Goals

**Goals:**
- Grouping as one more table beside the orderings and properties, read by the parser, the popover and the handler.
- A grouped list drawn the way Today's groups already are, so the two read alike.

**Non-Goals:**
- Grouping on Issues, which stays the one flat, paged list of everything, or a grouping choice on Today, which `shape-today` reshapes.
- Sub-grouping, collapsing a group, or capping a group with a "show all".
- Grouping by status: Backlog and Someday each hold one status.

## Decisions

### Grouping is decided in the handler, not the store

The store sorts by one field and pages; it has no notion of groups, and an issue under several labels or people would need a join that repeats rows. The handler reads every match in the ordering in effect, reads each issue whole as it already does, and puts each row under the group keys its issue gives (its priority, project, each label, each person it waits on or, under the other grouping, is owed to, its due bucket on the server's day). Groups are then sorted by the table's fixed order, so the ordering in effect survives within each group. The total is the store's count, which counts each issue once.

### No paging when grouped, and `page` refused

A page would cut across groups, so a grouped read asks for every match. `page` beside `group` is refused, as Today refuses `page`, rather than ignored, so a stale link says what is wrong; every grouping link already drops `page`.

### One group component for both lists

`todayGroup` becomes a shared group part, a heading and its rows, drawn by Today's panel and the work-list panel alike. A work-list group's heading carries its count; Today's Doing and Next keep their headings as they are, without one.

### Reset and the mark

The display's Reset leaves out `group` with the other display parameters, and the Display button's mark and name ("grouped by Project") cover it.

## Risks / Trade-offs

- [A grouped Backlog reads every issue whole] → one detail read per match, as the paged lists do per row; on a local SQLite file this is milliseconds per issue, and a backlog of hundreds stays well under a second. If it grows past that, the store can return the parts a row needs in the list read.
- [An issue listed twice] → under a label, Waiting on or Owed to grouping an issue with two labels or two people in that role shows twice; the total counts it once and each group's count counts its own rows, as Linear does.

## Tests

The web package tests this through its routes over a real store; the store's sorting and its `closed_at` filter are already tested in the store and are not tested again.

- `view-display`: Grouping choices, Not on Issues or Today, By priority, Every match on one page, Several labels, Due buckets and No paging when grouped through the pages; the inert design examples.
- Existing Today and work-list tests prove the ungrouped views are unchanged and are not duplicated.
- Choosing a grouping in a browser, with the popover staying open, is checked by hand.
