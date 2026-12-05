## Why

Backlog and Someday are long lists read 30 at a time, so the shape of the work (how much is urgent, which project is piling up, who is owed what, what falls due this week) shows only page by page. Grouped into buckets, a list reads as a few short lists, and the buckets themselves keep it from overwhelming; paging would cut across them, so a grouped view lists everything at once.

## What Changes

- **Grouping row.** The Display popover on Backlog and Someday gains a Grouping row above Ordering, with a field button opening a list as Ordering's does: No grouping, Priority, Project, Label, Owed to and Due date. There is no Waiting on grouping: neither view lists waiting issues, and only a waiting issue waits on anyone.
- **Groups.** A grouped view lists every matching issue under group headings, each with its name and count, in a fixed order per field: priorities urgent to low then no priority; projects and labels by name, then none; for Owed to, the people it is owed to by name, then no one; due date as Overdue, Today, This week, Later and No due date. Empty groups are left out. An issue with several labels or people is listed under each. The ordering applies within each group.
- **No paging when grouped.** A grouped view shows every match on one page and offers no paging; `page` on a grouped view is refused. Ungrouped, Backlog and Someday page 30 at a time as now.
- **URL.** `group` names the field, left out for no grouping; every link the view draws keeps it, the Display button's mark covers it, and the display's Reset clears it.
- **Unchanged.** Issues stays the flat, paged list of everything, and Today keeps Doing and Next; neither offers grouping. What Today shows and offers is reshaped by `shape-today`. Without `group`, every view is as it is now.
- The roadmap's `add-grouping` row, which planned an always-grouped Issues, is brought in line.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `view-display`: the Grouping row, the `group` parameter and its validation, grouped lists without paging, and grouping among what the Display button's mark and the display's Reset cover.

## Impact

- `internal/web`: a grouping table beside the orderings and properties; the parameter reader and links; the work-list handler reading every match when grouped and splitting the rows into groups; the work-list panel drawing group headings as Today draws Doing and Next; the design page's examples.
- Depends on `add-display-properties` for the Display popover's sections and Reset; `add-view-preferences` will save `group` with the rest of a view's state.
- No change to the store, the HTTP API, MCP or the command line. No migration.
