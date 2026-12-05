## Why

A row carries everything about its issue (people, labels, blockers, links, notes) because there is nowhere else to see it, so the lists are dense and hard to scan. A properties panel beside the list, as Linear has, holds everything about one issue, so a row can say only what a pass through the list needs and the rest is a click away.

## What Changes

- **Issue panel.** Each view gains a panel on the right, beside its list, that shows one issue whole: its id, title, status and priority, then labelled properties (Status, Priority, Project, Labels, Waiting on, Owed to, Due date, Snoozed until, Picked, Doing since and time doing, Created, Updated, Closed, Source), then its links, its notes in full, its parent and sub-issues, the issues it blocks and is blocked by, and its comments. Properties that do not apply say so ("No project", "No due date"). It is drawn from the workspace experiment's detail panel.
- **Actions.** The panel carries the actions a row has today: the status and priority menus, pick or unpick, and copy context. Editing the other properties is left to a later change.
- **Opening.** A row's title becomes a link that opens its issue in the panel, adding `issue` to the view's address, so a link opens it, Back closes it, and the list stays where it was. The panel's parent, sub-issue and relation entries open those issues in the panel too. A Close link leaves `issue` out. Every link the view draws keeps `issue`; view preferences do not save it.
- **Narrow screens.** Below the width where list and panel fit side by side, the panel takes the screen above the list, with Close returning to the list.
- **Slimmer rows.** The views' default properties become ID, Status, Priority, Due date, Waiting on and Project, with Doing since on Today as well; Owed to, Picked, Labels, Blocked by, Blocks, Links, Notes and the rest move to the panel and stay available as chips.
- An unknown or deleted issue opens a panel that says so, with the list as it is; a malformed id is refused.

## Capabilities

### New Capabilities

- `issue-panel`: the panel, what it shows, its actions, opening and closing through `issue`, its fragments, and its narrow-screen behaviour.

### Modified Capabilities

- `view-display`: the default properties of each view, and the promise that defaults draw rows as before, which now holds for the slimmer defaults.
- `web`: the Today, Backlog and Someday page requirements, which list what a row shows, now say what an issue shows across its row and its panel.

## Impact

- `internal/web`: a panel organism and its parts; the views' handlers reading the opened issue whole and answering a panel fragment for a request that targets it; list fragments carrying the panel out of band while one is open; the row's title as a link; the shell layout's third column and its narrow reflow; the properties table's defaults; the design page and an experiment.
- Depends on `shape-today` and `add-display-properties`; independent of `add-grouping`. `add-view-preferences` saves a view's state without `issue`, as it saves without `q` and `page`.
- No change to the store, the HTTP API, MCP or the command line: the issue read whole already returns everything the panel shows. No migration.
