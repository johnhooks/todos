## Why

The list says what is picked for today, but not what is being worked on now, and nothing records how long an item took. Logging time by hand was set aside as too much work. Every status change is already in history with its time, so a status for work in hand gives both, as a by-product of moving items along: Today can show what is going on and what comes next, and each item's time is read back from when it was doing.

## What Changes

- **A `doing` status,** beside `open`, `waiting`, `done` and `dropped`, for what is being worked on now. Like the others it says what is going on, not what happened.
- **Doing is part of today.** Setting an issue doing picks it for today, keeping the day it was first picked. A doing issue cannot be unpicked or snoozed: setting it back to `open` comes first. Going to `waiting`, `done` or `dropped` stops it as any status change would, and closing clears the pick as it does now.
- **Time doing, from history.** Each stretch from a move into `doing` to the next move out of it is read from history, so an issue worked on over several days has several stretches and nothing new is stored. An issue read alone carries when its current stretch began, if it is doing, and the time it has spent doing in all, its current stretch counted up to the read.
- **Doing counts as live.** The default list, label counts, project counts and blocking treat `doing` as they treat `open` and `waiting`, and marking a doing issue a duplicate drops it.
- **Schema.** `0005` rebuilds the issues table, since SQLite cannot change the status check in place. Ids, rows, revisions and the id sequence carry over.
- **Command line.** `todos start <id>...` sets issues doing; `todos reopen` sets them back to `open`. `--status doing` filters on it, and `todos show` shows when a doing issue started and its time doing. `todos today` keeps its order, each row's status saying `doing`.
- **HTTP API and MCP.** `doing` is a status like any other. An issue read alone carries `doing_since` and `doing_seconds`. The instructions count doing among the default statuses and the statuses searched for an existing item, and tell agents to set an issue doing, like picking it, only when the owner asks.
- **Today page.** When anything is doing, Today lists it first under Doing, then the other picks under Next; each doing row says since when. With nothing doing, the page is as it is now. The design page shows the new row and panel.

Ordering Next by hand is out of scope: the picks keep the store's order. Whether Next should be arranged by the owner, as Things arranges a day, is left for a later change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `todo-store`: the `doing` status, its pick for today and the rules for unpicking and snoozing it, time doing read from history, `doing` in the view's values and defaults, and the upgrade that rebuilds the issues table.
- `issue-relations`: a doing issue blocks, and is dropped when marked a duplicate.
- `labels`: label counts include doing issues.
- `projects`: a project's open count includes doing issues.
- `list-query`: the default view shown includes `doing`.
- `cli`: `todos start`, `doing` in the default list, and time doing on `todos show`.
- `http-api`: `doing_since` and `doing_seconds` on an issue read alone.
- `mcp`: the instructions' default statuses and the rule for setting an issue doing.
- `web`: Today's Doing and Next sections, and the design page's doing row and panel.

## Impact

- `internal/store`: `migrations/0005_doing.sql`; `StatusDoing` in `Statuses()`; the doing rules in `applyIssueRules`; time doing read in `GetIssue`; the live-status queries in views, labels, projects and relations written as not closed, so a status added later needs no hunt.
- `internal/cli`: `start`, and two lines on `show`.
- `internal/httpapi` and `internal/mcpserver`: the detail JSON, the status descriptions and the instructions, which stay under 2 KB.
- `internal/web`: the Today organism's sections, the doing detail, and the design page's variations.
- `fix-today-pick-day` is still open and modifies `todos today`; this change leaves that requirement alone, so the two apply in either order.
- No new dependency. Existing data is kept, and an older binary refuses the upgraded database as `upgrade_needed`.
