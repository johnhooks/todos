## Context

`add-issue-panel` put the selected issue in the view's address as `issue`, read by `parseFilters` and kept by `params()`, so every link, form and action `next` on a view's page names it. Opening an issue is a boosted GET targeting `#issue-panel`, answered with the panel, then the list section and view header out of band (`todayPanelAnswer`, `workListPanelAnswer`), because the list's 272 links and forms would otherwise go stale. Measured on a real list: 17 ms on the server, a 409 KB answer (346 KB of it the list, each row carrying its own priority and status menus), about 85 ms from click to paint. Rows and the panel's action forms post with `next` and redirect; `returnPath` accepts only a view's path. The panel is built by `newPanel` from `GetIssue`; `viewPanel` picks the address's issue, else the list's first, unless the `panel` preference hides it. Preferences are a key and value store (`store.Preferences`) that records no history; `remember` saves a view's state only for a request carrying `HX-Request` and `Todos-View-Choice`.

## Goals / Non-Goals

**Goals:**
- Choosing an issue shows a change in the same frame and answers in kilobytes.
- The address is the view only; a single issue has its own address.
- A view comes back with the issue it was left on.

**Non-Goals:**
- Lighter rows (one shared menu instead of two per row), which would speed every list swap; a change of its own.
- Moving filters or display out of the address, or stopping them adding history entries.
- Keyboard movement between rows.
- Editing on the issue page beyond the actions the panel already has.

## Decisions

### The selection is page state carried by a header

The extension reads the selected id from the page's own panel (a `data-` attribute on the live `aside`, never a class) and adds `Todos-Issue` to every request through `htmx:configRequest`. The views read it before falling back to the remembered selection and then the first row: one function, `viewPanel`, decides for a page load and a fragment alike, and marks the row. A cookie was the alternative; it would follow requests the page did not make and outlive the page, while a header goes only with the page's own requests and needs no clearing.

### Choosing loads the panel route, and nothing else moves

A title and the panel's issue links keep a real `href` to the issue page and carry `hx-get="/issues/{id}/panel"`, `hx-target="#issue-panel"`, `hx-swap="outerHTML"`, no push, and `hx-headers` with `Todos-View-Choice: true`. The route answers the panel alone and the status text; its actions' `next` is the page's address, taken from `HX-Current-URL` through `returnPath`, so they return to the view the panel sits in. Answering the panel alone is now safe because no link on the page depends on the selection. Reusing the view's route with `HX-Target` was the alternative; a route of its own is cacheable per issue, testable alone, and needs no view parsing.

### Optimistic mark and the slow-answer dim in the extension

On `htmx:beforeRequest` from an element that selects (a `data-select` attribute naming the id), the extension moves `issue--opened` and `aria-current` to the row with that id and remembers the previous one; on an `htmx:afterRequest` that did not succeed it restores it. A pure-CSS mark keyed to `htmx-request` was considered, but it lasts only while the request is out, and the answer no longer redraws rows, so the mark must move for good in the browser. The dim is timed by the extension too: it sets `data-waiting` on the panel 150 ms after the request if no answer has come, and the stylesheet dims a waiting panel. An `hx-indicator` with a delayed CSS transition was the first plan, but the design system draws no motion and a test holds the stylesheet to no `transition` at all.

The live panel names its issue in `data-selected` only when it was selected on the page (the panel route, or a list request naming it); a panel a page load drew, remembered or first, names none, so the extension sends no `Todos-Issue` after a page load and a phone, which leaves that panel out, never has it brought back above the list by a pick or a filter.

### Remembered per view as a preference

The panel route saves `selected:` and the view's path when the request is htmx's, carries `Todos-View-Choice`, and `HX-Current-URL` names a view; the value is the id. A page load reads it; an issue that no longer exists or is deleted falls back to the first row without deleting the preference, and an issue that has left the list is still shown, unmarked. Saving on a GET follows `remember`: the custom header is what a cross-site request cannot send without a preflight.

### `issue` leaves the parser

`filterSet.Issue`, `opened`, `closed`, the `issue` case in `parseFilters` and `saved()`'s exclusion go; `issue` becomes an unsupported parameter, answered 400 like any other, which turns an old link into a clear refusal rather than a silent ignore. `hideToggle` no longer needs to push or drop anything. The panel answers that resend the list and header are deleted.

### The issue page reuses the panel's parts

`GET /issues/{id}` renders the shell with a `section#issue` holding the panel's head, actions, properties and boxes, drawn by the same components with a third placement for the actions: menus named for the page (`priority-menu-7-page`), forms targeting `#issue`, and `next` the page's address. A request htmx made answers that section alone, with autofocus and the status text, as a list fragment does. The confirm route takes its target from `next`: `#issue` when `next` is an issue page, `#list` otherwise. `returnPath` accepts `/issues/` followed by digits only, so `next` cannot point at `/issues/4/context` or any other route.

## Risks / Trade-offs

- [The panel can show an issue that left the list, unmarked] → intended, so a pick from the panel does not swap the issue away; choosing another row moves on.
- [A header the server trusts for display] → it only chooses which issue to draw, a read the user could make anyway; a malformed value is ignored.
- [Reload on a phone draws no panel, though one is remembered] → as with the first issue now: the remembered issue is drawn as the default and left out on a narrow screen.
- [Old `?issue=` links break with 400] → links were only ever made on this machine; the refusal names `issue`.
- [A write per choice] → one small upsert that skips an unchanged value, outside the history.

## Tests

The web package tests this through its routes over a real store; the store's preferences and the issue read are tested in the store and not again.

- `issue-panel`: Everything about an issue and the rest through `GET /issues/{id}/panel` and the views; The first issue by default, An empty list, Back as it was left, A remembered issue that is gone, Hidden on every view, An issue chosen while hidden, Close, Bad state; Selecting an issue's scenarios; existing panel tests move off `?issue=`.
- `issue-page`: Everything on its page, Unknown or deleted issue, Malformed id, Picked from its page, Done from its page (through the confirm route's target and the redirect), Without script (the title's `href`).
- `pick-actions`: Back to an issue page, beside the existing return tests.
- `htmx-extension`: the selection header and the optimistic mark are browser behaviour, checked by hand in the hand check, with the existing htmx allow-list and attribute tests extended for the title's `hx-get`, `hx-headers` and `hx-indicator`.
- The 85 ms and 409 KB baselines are measured again by hand after the change.
