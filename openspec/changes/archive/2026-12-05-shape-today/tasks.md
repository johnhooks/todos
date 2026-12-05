## 1. Today's controls

- [x] 1.1 Give Today's definition `Offers: person`, no search and no toggles or properties; refuse `q`, the other filter fields, `subissues` and `props` on Today through `errs.Field` and `refuse`; draw no search box and only Ordering in the Display popover. Rework `TestTodayFilters`' Doing only into the refusal and add tests for Only Person on Today and One person's picks; update Fields per view in `filters_test.go` and the Today cases of the toggle and property tests in `properties_test.go`; verify they pass.

- [x] 1.2 Offer Display properties on Today again: `Bare` leaves out only the toggles, `props` is accepted on Today, and Today's Display popover draws its chips. Update Only Person on Today and A plan to read, not set up in `filters_test.go` so they check chips are offered and `props` is accepted; verify they pass.

## 2. Done and dropped

- [x] 2.1 Read what closed today as list items (done or dropped, `closed_at` on the server's day, live, newest first, the person filter in effect) and draw it after the picks as a folded `details` with an id, its summary "Done and dropped" and its count, with a condensed row part. Add tests for Wrapped up today, Nothing wrapped up and One person's wrap-up; verify they pass, and that "N picked" in `today_test.go` is unchanged.
- [x] 2.2 Keep the fold open across a swap in the `todos` extension, by its id, in the same task as the swap.
- [x] 2.3 Try the condensed fold as `experiment_done_today.templ` beside the workspace experiment's, in light and dark at desktop width and at 360 CSS pixels; delete it once promoted. Draw Today with an opened fold on the design page from made-up data, without links, and extend the design page test to check it; verify it passes.

## 3. Documentation

- [x] 3.1 Update `docs/design-system.md` (what Today offers, the fold and its condensed rows, the extension keeping the fold open) and `docs/roadmap.md`. Hold no real task data.

## 4. Verification

- [x] 4.1 For each added or changed test, break the behaviour it guards on a temporary copy (offer priority on Today, accept `q` on Today, count closed issues in "N picked", draw actions on a closed row, list yesterday's closings, ignore the person filter in the fold) and confirm the test fails; restore.
- [x] 4.2 Run `make check` with Go's test cache on, `openspec validate shape-today --strict` and main-spec validation.
- [x] 4.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark: Today's header with no search box and the trimmed popovers, marking an issue done and dropping another, opening the fold and picking an issue with it open (it stays open), and a person filter narrowing both lists.
