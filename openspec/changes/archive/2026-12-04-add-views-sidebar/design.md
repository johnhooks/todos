## Context

Backlog and Someday share one handler, `workList`, which decides a page's fixed filters by branching on its path: `readWorkSelection` builds the status, deleted, snoozed and today filters from `d.Path`, and after the list is read each row's detail is checked again against the same rules, because a detail read can be newer than the list. Someday adds its rows' `blocks` targets, again by path. Today has its own handler: unpaged, Doing then Next. `returnPath` accepts only `/today`, `/backlog` and `/someday` as where an action sends the browser back. The shell menu and the narrow navigation each hold their own list of the three pages.

The store's issue list applies its own defaults when a view has no filter on a field: status open, doing or waiting, not snoozed, not deleted (`views.go`). A filter on the field replaces the default.

## Goals / Non-Goals

**Goals:**
- One definition per view that the handler, the menu, the narrow navigation and `returnPath` all read, so a fifth view is one more definition.
- Keep locked and default filters apart in the definition now, though both apply the same way, so `add-filter-popover` can let a default be removed without reshaping anything.

**Non-Goals:**
- Views kept in the store, or saved by the owner.
- Counts in the menu: actions swap only the list panel, so counts would need an out-of-band update on every fragment as well as a query per view per request.
- Moving Today onto the shared handler. Its Doing and Next split is grouping, which `add-display-popover` takes up.

## Decisions

### A view is a value in `internal/web`

A view definition holds its name, its path, its locked filters, its default filters, whether its page pages and offers filter controls, and whether its rows show their `blocks` targets. The four are one ordered slice: the menu and the narrow navigation range over it, `returnPath` accepts any of their paths, and `workList` looks its view up by the request's path instead of branching on it. Today's definition gives its handler the picked filter and offers no controls.

*Alternative: a view type in the store.* The store already has `query.View` for a request; a saved view needs a table and a way to edit it, which nobody has asked for yet. A value in the web package is enough, and moving it later changes where it is kept, not its shape.

### Issues overrides the store's defaults explicitly

Issues has no locked filters. Its default filters are status `is_any` open, doing, waiting and someday, snoozed `is_any` true and false, and deleted false. Naming snoozed and status explicitly replaces the store's own defaults, which would otherwise drop snoozed and someday issues. Done and dropped are left out by the status default, so `add-filter-popover` makes closed issues reachable by letting that default go.

### The recheck reads the definition

Today a row whose detail no longer belongs to the page is skipped, by rules written per path. Each definition carries a predicate over an issue's detail that mirrors its locked and default filters: Backlog, open and not picked and not snoozed; Someday, someday; Issues, one of its four statuses. The predicate is beside the filters it mirrors, so the two change together.

*Alternative: drop the recheck.* The list and the detail are separate reads; without it a row picked between them would show on Backlog with a pick button the store would refuse.

### `GET /issues` beside `/issues/{id}/...`

`GET /issues` is its own pattern on the mux and does not overlap the per-issue routes under `/issues/{id}/`. Its page and fragment are Backlog's with the Issues definition; its rows come from `newIssueRow`, which already decides pick and unpick from the issue's own state.

## Risks / Trade-offs

- [A predicate drifts from the filters it mirrors, and rows appear or vanish after an action] → each view's membership test lists issues of every state and reads them back through the page, so a predicate that disagrees with its filters fails there.
- [Issues lists more than a page; the full list is about 120 live issues] → it pages at 30 like Backlog, in the store's default order.
- [The menu gains a fourth row and the narrow navigation a fourth link] → checked on `/design` at 360 CSS pixels in light and dark, as the shell requirement already asks.

## Tests

The web package tests this change through its routes, over a real store, as the work-list tests do now; no store, API or MCP test changes, since none of their behaviour does.

- `views`: Issues membership across every status, snoozed and deleted; a waiting unpicked issue on Issues and on no other page; actions per state on Issues rows; an action's redirect back to `/issues` with the query; the Issues fragment. The locked-filters scenario extends the existing Backlog and Someday membership tests with the parameters set, rather than adding a second membership test.
- `web`: the menu and the narrow navigation list four views under "Views" with exactly one current, including on `/issues?q=x&page=2`; `returnPath` keeps `/issues?...` and still sends anything else to `/today`. The shell, fragment and filtering tests that range over the pages gain `/issues` as a row, not new tests.
