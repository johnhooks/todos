## Why

The Display popover holds only the ordering, though a row can show far more than a pass through the list needs: a triage pass wants priority, title and due date, a "who do I owe" pass wants the people, and fields the store already keeps (when an issue was created or changed, its source, its sub-issues' progress, its comments) appear on no row at all. Linear's Display popover lets each view choose its properties and whether sub-issues show; ours can do the same with what the store already has.

## What Changes

- **Display properties.** The Display popover gains a "Display properties" section of chips, one per property a row can show: ID, Status, Priority, Due date, Waiting on, Owed to, Picked, Doing since, Project, Labels, Blocked by, Blocks, Links and Notes, which rows show now, and Created, Updated, Closed (on Issues), Source, Snoozed until, Sub-issues and Comments, which no row shows yet. A chip turns its property on or off for that view. The title and the row's actions always show.
- **In the URL.** The properties in effect are carried in a `props` parameter, left out while they are the view's defaults, so a view's whole state (filters, search, ordering, toggles, properties) is its address and a link shows exactly what was seen. Remembering each view's last state is `add-view-preferences`, which follows this change.
- **Show sub-issues.** A toggle that hides issues with a parent, so a view lists only top-level work. On by default on every view.
- **Show snoozed.** A toggle that lists snoozed issues with the rest: off by default on Backlog and Someday, which hide them now, and on by default on Issues, which lists them now. Today lists its picks as now and offers no toggle.
- The two toggles are carried in the URL too and kept by every link the view draws; the Display button's mark shows while a toggle, the ordering or the properties differ from the view's defaults.
- **Reset display.** While anything in the Display popover differs from the view's defaults, the popover ends with a Reset link, as Linear's does, that puts the ordering, toggles and properties back and keeps the filters and search.
- **Defaults unchanged.** With none of the new parameters, every view lists and draws its rows exactly as it does now.
- **Later.** Grouping, with each group capped and a link to see all of it, no paging in a grouped view, and Issues as an always-grouped overview rather than a paged list, are a later change, recorded on the roadmap.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `view-display` (added by `add-display-popover`): the Display properties section and its `props` parameter, the Show sub-issues and Show snoozed toggles and their parameters, and how rows draw the properties in effect.
- `views`: Backlog's and Someday's "not snoozed" becomes a default the toggle can remove instead of a locked filter, and Issues' listing of snoozed issues becomes its default for the same toggle.

## Impact

- `internal/web`: a properties table beside the orderings, read by the parameter reader; the chips as boosted links like the ordering links; the row parts drawing only the properties in effect, with the new details; the two toggles in the parameter reader and the view definitions; the design page's Display example.
- Depends on `add-display-popover` for the Display popover, the ordering row and popovers staying open across a swap.
- No change to the store, the HTTP API, MCP or the command line; the store already returns every field drawn. No migration.
