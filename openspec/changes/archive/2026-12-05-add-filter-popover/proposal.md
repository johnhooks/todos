## Why

A view can only be narrowed by search, one project and one person, from a form of selects that sits above every list. The store already filters on status, priority, project, label, person, due date and blocking; a filter popover with chips, as Linear has, puts those on every view, and lets the Issues view's default leave out done and dropped only until the owner wants to see them.

## What Changes

- **View header.** Each view gets a header above its list panel, as Linear's has: a header bar with the view's name (and Today's day), and under it a tools row, present even when nothing is filtered, with the search box and chips on the left and the Filter button on the right. The panel keeps the count, the rows and the paging. A fragment carries the header out of band, so a pick or a filter refreshes both.
- **Filter popover.** The Filter button opens a popover listing the fields the view offers; each field opens a submenu of its values. A value is a link: following it adds the value to the view's filters, or removes it if it is already there, and the list updates in place with the address following, so a filtered view is a link that can be kept and the browser's back undoes a step.
- **Fields.** Status (Today: open, doing, waiting; Issues: all six), Priority, Project, Label, Person, Due date (overdue, due today, due within seven days, no due date) and Blocked (blocked, not blocked). Backlog and Someday offer no Status. Status, Priority, Project and Label take any number of values, matched as "is any of"; Person, Due date and Blocked take one, and choosing another replaces it, since the store combines filters with AND and cannot say "this person or that one".
- **Chips.** Each active filter shows as a chip in the header's tools row, "Priority is urgent, high", with a control that removes it. A view's default filters show as chips too and can be removed: removing Issues' status default lists done and dropped issues. Locked filters never show and cannot be removed. A Reset link returns the view to its defaults.
- **URL.** One readable parameter per field, values comma-separated: `/backlog?priority=urgent,high&label=review`, `/issues?status=all`. Search stays `q`, in a box in the header's tools row. Changing a filter returns to page 1.
- **Today takes filters.** Today accepts the same parameters for the fields it offers and keeps its Doing and Next split over the picks that match. It still never pages.
- **BREAKING** for links only: the Search, Project and Person form is replaced by the header's search box and the popover. `project` and `person` keep their names; `project` now takes a list of ids.

## Capabilities

### New Capabilities

- `view-filters`: the view header, the filter popover, its fields per view and their values, the chips, the URL parameters and their validation, default filters that can be removed, and filters on Today.

### Modified Capabilities

- `web`: "Filtering and paging work lists" hands its filter parameters and controls to `view-filters` and keeps paging, the redirect past the last page and the 400 for bad input; it covers Today's filters as well as the paged views'. "List fragments" adds the view header, out of band, after the panel.

## Impact

- `internal/web`: the popover, submenu and chip parts and their styles (tried first as an experiment); the parameter reader in `work_lists.go`, which now builds a view's filters from the fields its definition offers; Today's handler reads the same parameters; the design page's work-list examples.
- Depends on `add-views-sidebar` for the view definitions and the Issues view.
- No change to the store, the HTTP API, MCP or the command line. No migration.
