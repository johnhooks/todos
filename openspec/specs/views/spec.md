# views Specification

## Purpose

The pages' lists of issues as views: each a named set of locked filters, default filters and a default order, so Today, Backlog, Someday and Issues follow one model that filters and display options can build on.

## Requirements

### Requirement: Views
A view SHALL be a named list of issues with its own route, defined by its locked filters, its default filters and its default order. Locked filters SHALL define the view and SHALL always apply: no query parameter or control on the page SHALL remove, replace or widen them. Default filters SHALL apply as well, unless the page's controls remove one. Filters a page's controls offer SHALL combine with the locked and default filters by AND, so they only narrow the view. Deleted issues SHALL be in no view.

#### Scenario: Locked filters hold
- **WHEN** an open, a waiting and a someday issue exist and `/backlog` and `/someday` are requested with every filter they accept set to match all three
- **THEN** Backlog lists only the open issue and Someday only the someday issue

#### Scenario: Controls only narrow
- **WHEN** `/issues?q=review` is requested while a waiting issue and a done issue both have "review" in their titles
- **THEN** the waiting issue is listed and the done issue is not

### Requirement: The four views
There SHALL be four views, in this order:

| View | Route | Locked filters | Default filters | Order |
|---|---|---|---|---|
| Today | `/today` | picked for today | none | Doing, then Next, as Today does now |
| Backlog | `/backlog` | status open, not picked | not snoozed | the store's default |
| Someday | `/someday` | status someday | not snoozed | the store's default |
| Issues | `/issues` | none | status open, doing, waiting or someday; snoozed or not | the store's default |

Today, Backlog and Someday SHALL keep the membership, order, grouping, paging, rows and actions they had before this change. Issues SHALL list snoozed issues as well as unsnoozed ones. Backlog's and Someday's "not snoozed" and Issues' "snoozed or not" SHALL be the defaults the Show snoozed toggle of `view-display` replaces; no other parameter SHALL reach them.

#### Scenario: Issues membership
- **WHEN** open, open and picked, doing, waiting, snoozed open, someday, done, dropped and deleted issues exist and `/issues` is requested
- **THEN** it lists the open, picked, doing, waiting, snoozed and someday issues and not the done, dropped or deleted ones

#### Scenario: Waiting without a pick is found
- **WHEN** a waiting issue is not picked for today
- **THEN** it is on no page but Issues, and Issues lists it

#### Scenario: Snoozed is a default
- **WHEN** an open issue snoozed until a later day exists and `/backlog` and `/backlog?snoozed=show` are requested
- **THEN** the first does not list it and the second does

### Requirement: Issues page
`GET /issues` SHALL show the Issues view with the heading "Issues", its matching total and the current page of at most 30 issues, with an empty state when none match, under the same filtering, paging, redirect and error rules as Backlog. Its rows SHALL be drawn as Backlog's rows are, with the same details, links, notes, priority button, status menu and copy context, and SHALL offer the pick action or the unpick action exactly where the issue's own state allows it, as on every page. Its list panel SHALL carry the `id` `list`, a request to it with `HX-Request: true` SHALL be answered with the panel alone as Backlog's is, and an action on one of its rows SHALL return to `/issues` with the request's query. Reading it SHALL record no history.

#### Scenario: Issues page
- **WHEN** 35 issues match the Issues view and `GET /issues` is requested
- **THEN** the page shows the heading "Issues", a total of 35, the first 30 rows in the store's default order and a link to page 2

#### Scenario: Actions follow each issue's state
- **WHEN** Issues lists an open unpicked issue, a picked open issue, a doing issue and a someday issue
- **THEN** the first row offers pick, the second offers unpick, the doing and someday rows offer neither, and every row has its priority button and status menu

#### Scenario: An action returns to Issues
- **WHEN** an issue is picked from `/issues?q=review&page=2`
- **THEN** the response redirects to `/issues?q=review&page=2`, or the last page if that page no longer exists

#### Scenario: Issues fragment
- **WHEN** `GET /issues?q=review` is requested with `HX-Request: true`
- **THEN** it answers the Issues list panel alone, with `id="list"`, as Backlog's fragment is answered
