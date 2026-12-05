## Context

The shell lays out a left menu and a main area holding the view header and one list panel (`section#list`), the page's only `section`. A list fragment is that panel plus the header and modal dock out of band and the status update; the `todos` extension keeps the header's popovers and Today's fold open across a swap. Rows are built by `newIssueRow` from the issue read whole (`GetIssue`), which already returns everything the panel needs: the issue with its people, labels, blockers and counts, its parent and sub-issues, links, comments, relations, and its time doing. A row's actions are forms that post and redirect to `next`, boosted to replace `closest section`. The workspace experiment drew a detail aside beside the list: a head with priority and title, actions, a field list, and boxes for links, notes, sub-issues and history.

## Goals / Non-Goals

**Goals:**
- One issue whole beside the list, without leaving the view or losing its place.
- Short rows by default, with nothing about an issue out of reach.
- The panel's links and actions working without script, as every page does.

**Non-Goals:**
- Editing properties other than status and priority, adding comments, or changing links or notes in the panel; `add-web-actions`.
- History in the panel.
- Keyboard navigation between rows (up and down to move the opened issue).

## Decisions

### `issue` is a parameter like any other

The opened issue is a parameter of the view's address, read by `parseFilters` beside the others and kept by every link through `params()`, so a link opens it, Back closes it, and an action's `next` returns to it. It is not view state: `add-view-preferences` saves the parameters `view-filters` and `view-display` describe, and `issue` is neither, so it is never saved. It may name an issue outside the list; the panel does not depend on the list.

### A third column, not an overlay

The view becomes a grid: the header across it, then the list column and, while the panel shows, the panel column, level with the list's top as Linear's is, so the list keeps its scroll and its rows stay readable beside the panel. Below the width where both fit, a chosen issue's panel stacks above the list at full width with Close first. The panel is an `aside`, so the list panel stays the page's one `section`.

### Always there, hidden for every view

The panel is part of the layout, as Linear's is, not something that appears: with no issue named it holds the list's first issue, so arriving at a view shows something; the selection then follows the list, so a pick that takes the first row away moves the panel to the next. The address names an issue only when one was chosen, so it stays the view's state and a link stays exact. Hiding is one preference for every view, a key in the preferences table, since it is about the screen, not a view: a toggle in the header and the panel's Close post to `POST /panel` (it writes, so it is a form, not a link) and return to the view. An issue the address names is shown even while hidden, since choosing it asks for it, and hiding returns to the view without it. On a phone the first issue is left out by a class, so the list stays at the top; a chosen one is shown above the list.

### The panel answers with the list, and rides along with it

A title link, the panel's issue links and Close carry `hx-target="#issue-panel"` and `hx-push-url="true"`; the server answers a request whose `HX-Target` is the panel with the panel, focused and announced, and the list panel and the header out of band, without focus. The list's links and its actions' `next` were drawn before the opening and name the issue opened then, or none; answering the panel alone would leave them stale, so a pick from a row would close the panel and a filter would drop the issue, and the opened row's mark would stay on the old row. Drawing them again costs one list read per opening, milliseconds on a local file, and needs no script; rewriting `issue` in the list's links from the address bar in the extension was the alternative, and was rejected as more client code to keep right. The list's height does not change, so the page keeps its scroll. Every list fragment answered with `issue` in the address carries the panel out of band, so a pick or a filter refreshes it. The panel's action forms post as a row's do, with `hx-target="#list"`, and the answer's out-of-band panel refreshes it. With no issue opened, the page carries an empty panel slot, so a first opening has a target.

### One reading of the issue

The handler reads the opened issue whole once, by the same `GetIssue` the rows use, and builds the panel's parts from it; deleted and missing issues are told apart by the read's error, as the rows already do. The panel draws every property in a fixed order, independent of the properties a row shows.

### Slimmer defaults in the table

The property table's default column changes; nothing else moves. The rows draw whatever is in effect, so the panel's arrival and the slimmer rows ship together and no row loses information without the panel there to hold it.

## Risks / Trade-offs

- [Existing row tests assert details now off by default] → they move to `props` naming what they check, or to the panel where the detail is the panel's; the "Defaults draw rows as before" scenario keeps the old look reachable through `props`.
- [A wider layout on a laptop] → the list column has a minimum width; below it the panel stacks, so neither is squeezed unreadable.
- [Two parts of the page refreshed by one answer] → the panel rides out of band as the header does, a pattern already used and tested; an opening refreshes the list the same way, without focus, so it does not move.

## Tests

The web package tests this through its routes over a real store; the store's issue read is already tested in the store and is not tested again.

- `issue-panel`: Everything about an issue, What does not apply, Actions in the panel, A row opens its issue, Close, An issue that is not there, Bad issue, the panel's answer with the list and header out of band, the panel out of band in a list fragment, A change refreshes the panel, the inert design examples.
- `view-display`: Slimmer defaults and Defaults draw rows as before; existing property tests updated to the new defaults.
- `web`: the Today, Backlog and Someday page tests updated so a detail now off by default is checked in the panel.
- Opening in a browser and A phone are checked by hand.
