## Context

See proposal.md for why. What this builds on:

- `add-issue-context-copy` (not yet archived) adds the actions area at the end of a row's first line, the flat outlined `issue__action` look, Lucide icons with hidden names, and the rule that no page holds inline script.
- The store's `UpdateIssue` takes `Today *bool`. Pick keeps the day first picked; unpick of a doing issue, and pick of a closed or someday issue, are refused as `invalid` naming `today`. Writes take a `via` from the context.
- The pages have never written. `todos serve` already puts every route, pages included, behind the loopback `Host` check and `http.CrossOriginProtection`, which refuse unsafe cross-origin requests before a handler runs; the CSP already allows `form-action 'self'`.
- Backlog lists open, unsnoozed, unpicked issues; Today lists picks; Someday lists someday issues. `workListError` maps `invalid` to a 400 error page, the precedent for a refusal.

## Goals / Non-Goals

**Goals:**
- Pick and unpick from a row with one click, working without script.
- Everything the store already decides stays the store's: the pages add no rule about what may be picked.
- A refused or stale request leaves a clear page, never a silent no-op or a half write.

**Non-Goals:**
- Updating the row in place, undo, a reason, bulk pick, drag to Today.
- Promoting a someday issue and picking it together.
- Other write actions (done, snooze). The form-button action built here is what they would reuse.

## Decisions

### A plain form post and a redirect, no script

Each action is a `<form method="post">` holding one button; the handler writes and answers 303 to the page it came from. Reloading never resubmits, the pages stay server-rendered truth (counts, grouping, paging), and nothing new loads. The cost is that the page reloads and scroll resets.

Alternative: `fetch` from `copy.js`, then edit the row. Rejected: the row must leave Backlog or Today, the counts and the Doing/Next grouping must change with it, and that duplicates what the server already renders. If reload feels bad in use, a later change can enhance the form (fetch, then swap in the response) without changing the routes.

### Return by an allowlisted `next`, not `Referer`

The form carries `next`, the page's own path and query (`/backlog?q=review&page=2`), so filters survive. The handler redirects to it only when it is `/today`, `/backlog` or `/someday` alone or with a query, and to `/today` otherwise. `Referer` is not used: browsers and extensions strip it, and trusting a free-form address is an open redirect.

If the pick empties the last row of a page, the reload lands on a page past the end, which the page already answers with a way back to page 1.

### No revision precondition

Pick states an intent about one flag; picking a picked issue keeps its first day and writing the same state again changes nothing. A revision check would turn a second tab's unrelated edit into a stale error on a one-click action. The store's own rules still refuse what is no longer allowed (closed in the meantime, for example), and that refusal shows.

Alternative: carry the row's revision in the form. Rejected for the reason above; it also makes a long-open tab's every click fail.

### Refusals and misses

Not found or deleted answers the pages' 404 (as the context route does). An `invalid` error from the store answers a 400 error page with the field and the store's public message, as `workListError` does. Anything else is `fail`, a logged 500. The pages add no check of their own for "is this issue pickable"; they ask the store and show its answer.

### Which row carries which action

The row gains two facts computed once in `newIssueRow` from what the page already read: pickable (status open or waiting, not picked) and unpickable (picked, not doing). Someday, closed and doing issues get neither, mirroring the store's refusals so a button is not offered only to be refused. A stale page can still post a refused move; that is the Refusals path. The page's own path and query reach each row as a field the handler sets, so a row knows its `next`.

Alternative: show both actions on every row and let the store refuse. Rejected: half the buttons would fail.

### Design page and experiments are inert

The design page and experiments draw made-up issues whose ids can equal real ones. They draw each action as a disabled button outside any form, so no click can write. The same flag that marks a row inert is set where the design data builds its rows.

### The first write, on purpose

The write path is the existing server's, which is the point: the loopback Host rule and cross-origin protection apply to a page form post exactly as to an API write. A same-origin browser form sends `Sec-Fetch-Site: same-origin`; a cross-site page posting to the server is refused before any handler, and a request with neither header is a local tool, which the API already allows. The entry point `web` marks these writes in history, which the history spec already names.

### Form buttons share the action look

`.issue__action` styles both the copy link and the form button, with a reset for a button's default font and padding. Disabled is a dashed outline in the same line colour, no fill change, and no cursor. Pick uses Lucide's `calendar-plus`, unpick `calendar-minus`; each action's name is hidden text plus a `title`, as the icon rule requires. The area orders pick or unpick first and copy context last.

## Risks / Trade-offs

- [A mis-click picks or unpicks the wrong row] → The counterpart action is on the next row's page, no data is lost, and history records the write with entry point `web`.
- [A made-up issue on the design page picks a real one] → Inert actions outside any form, with a test that scans the design page and experiments for any form.
- [Cross-site forms] → The server's request protection, tested once at the server layer rather than again in the pages.
- [A page that reloads loses scroll] → Accepted for now; enhancement stays possible without changing routes.
- [The row's facts drift from the store's rules] → A refused move shows the store's message, and the rules live only in the store.

## Migration Plan

Archive `add-issue-context-copy` first, so this change's `web` delta applies to the requirement it modifies. No data migration; rolling back removes the routes and the forms.

## Tests

Per docs/testing.md, one layer owns each behaviour:

- Pages, through the pages handler over a real store: Pick from the backlog, Unpick from Today (both check the redirect, the issue's state and the changeset's entry point `web`), Already in the wanted state (revision and history unchanged), Nowhere else to go (one row per distinct kind of bad `next`), Refused by the store (one case, doing unpick, proving the 400 page; the store's own tests own the rules), Unknown or deleted issue, Malformed id, Wrong method, Backlog rows pick, Today rows unpick unless doing, Someday rows offer neither, Design page is inert.
- Server layer, where the pages are mounted: Cross-origin post, one test that a cross-site POST to a pick route is refused and the issue unchanged. The request protection itself is tested with the API.
- Not tested by a program: how the button looks and behaves in a browser, checked by hand on `/design` and the three pages in light and dark.
