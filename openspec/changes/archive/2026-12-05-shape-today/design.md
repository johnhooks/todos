## Context

Every view is a definition in `views.go` (locked filters, defaults, the filter fields it offers, its statuses, its snoozed default) read by `parseFilters` and the tables in `display.go`. Today offers every filter field, the search box, Show sub-issues and the property chips, as the other views do, because the header and the Display popover draw whatever a view offers. Today reads every pick at once and splits Doing from Next in the handler; closing an issue clears its pick, so a closed issue leaves Today. The `todos` extension notes the header's open popovers before a swap and opens them again in the same task after it. The workspace experiment drew a "Done today" fold under Today: a `details` with a count in its summary and one line per issue.

## Goals / Non-Goals

**Goals:**
- Today offering only what helps a day's plan: the person filter and the ordering.
- A record of what was wrapped up today that stays out of the way until opened.

**Non-Goals:**
- Reopening or acting on a closed issue from the fold.
- Changing Backlog, Someday or Issues.
- A day other than today, or a logbook of past days.

## Decisions

### The view definition says what Today offers

Today's `Offers` becomes `person` alone, and the definition gains two flags, `NoSearch` and `Bare` (no toggles), rather than special cases in the header: the parser refuses `q` and `subissues` where the view does not offer them, the header draws no search box, and the Display popover draws Ordering and Display properties, so Today's rows can show more than their defaults when a day needs it. Today's status filter goes with the others, so `allows` has no status to check there; the locked "picked" still decides membership.

### Done and dropped is a second read of list items

One more list read: status done or dropped, `closed_at` on the server's day, live, ordered by `closed_at` descending, with the person filter in effect. The rows need only the glyph, id and title, which a list item carries, so no issue is read whole. It ignores the ordering in effect: a record of the day reads newest first.

### A native fold, kept open by the extension

The group is a `details` with an id, folded when drawn, so opening and closing need no script and a page without script works. A swap replaces the panel and with it an opened fold; the extension notes whether the fold with that id was open before the swap and opens it again in the same task after it, as it does for the header's popovers, so no frame shows it folded. It finds the fold by id, never by a class.

### Condensed rows

A closed row is its own small part: the status glyph as a mark, not a menu, the id and the title, muted, with no actions. The experiment struck the titles through; the glyph already says done or dropped, so they are left plain. Nothing in it invites working from it.

## Risks / Trade-offs

- [A link with a Today filter that no longer exists] → `/today?priority=high` from before this change now answers 400 naming `priority`, as any filter a view does not offer does; a saved preference with one is dropped by `add-view-preferences`' rule for a state that no longer reads.
- [A busy day] → the fold is closed until opened and each issue is one line.

## Tests

The web package tests this through its routes over a real store; the store's `closed_at` filter and sorting are already tested in the store and are not tested again.

- `view-filters`: Only Person on Today, Doing only, One person's picks, Fields per view (Today's popover), and the View header's missing search box on Today.
- `view-display`: Wrapped up today, Nothing wrapped up, One person's wrap-up; Today offering no toggles or chips, and refusing `subissues` and `props`.
- `web`: `q` on Today refused, beside the existing Today tests.
- `htmx-extension`: Open across a pick and Closed stays closed are checked by hand in a browser, as the popovers staying open are.
