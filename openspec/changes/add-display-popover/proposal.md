## Why

Every view lists in the store's default order, priority first, and nothing on a page can change it, though the store sorts by due date, creation, last change, title and closing as well. A Display popover, as Linear has, lets a view be read by what is due soonest or what changed last, and gives the later display options (visible properties, grouping) a place to go.

## What Changes

- **Display popover.** Each view's header gains a Display button beside Filter that opens a popover with an Ordering section: Priority, Due date, Created, Updated and Title on every view, and Closed on Issues, each with its two directions named for what they mean ("Urgent first", "Low first"; "Soonest first", "Latest first"; "Newest first", "Oldest first"; "A to Z", "Z to A"). The current ordering is marked. A choice is a link, and the list updates in place with the address following, as a filter does.
- **URL.** `order` names the field and `dir` the direction, `asc` or `desc`; `dir` is left out when it is the field's own direction (priority, due date and title ascending; created, updated and closed descending). `/backlog?order=due`, `/issues?order=updated&dir=asc`. Changing the ordering returns to page 1; filters, search and paging keep it.
- **Defaults unchanged.** Without `order`, every view keeps its default order, the store's priority order. Today orders within Doing and within Next, and still never pages.
- Visible properties and grouping are left for later changes.

## Capabilities

### New Capabilities

- `view-display`: the Display popover, its ordering choices and directions, the `order` and `dir` parameters and their validation, and ordering on Today.

### Modified Capabilities

None. The filter and paging requirements already keep every other parameter of a request, so they carry `order` and `dir` without changing.

## Impact

- `internal/web`: the Display button and popover parts and their styles (tried first as an experiment); the parameter reader takes `order` and `dir` and sets the view's sort; Today's handler applies the sort within its groups; the design page's work-list examples.
- Depends on `add-views-sidebar` for the view definitions and on `add-filter-popover` for the view header, the boosted-link pattern and links that keep every other parameter.
- No change to the store, the HTTP API, MCP or the command line. No migration.
