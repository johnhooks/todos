## 1. Parameters

- [ ] 1.1 Add the ordering table to `internal/web` (URL word, store field, own direction, views it is offered on) and read `order` and `dir` with the filter parameters, rejecting through `errs.Field` and `refuse`. Add a table test through the pages for Soonest first, Reversed, Closed only on Issues and Bad ordering; verify it passes.
- [ ] 1.2 Pass the sort to Today's read and keep the Doing and Next split. Add a test for Today by due date; verify it and `TestToday` pass.
- [ ] 1.3 Add a test for Filters keep the ordering on `/backlog?order=due&page=2` (filter links, chip links and paging links carry `order=due`, filter links no `page`); verify it passes, and that it fails if a link drops `order`.

## 2. Popover

- [ ] 2.1 Try the Display button, its mark for a non-default ordering, and the popover's Ordering section as `experiment_display.templ` on real rows, in light and dark at desktop width and at 360 CSS pixels, and check it in a browser before the stylesheet is final.
- [ ] 2.2 Add the Display button and popover parts with links built from the request's parameters (`page` dropped, `dir` and `order` left out where they are the default), the current ordering marked with `aria-current` and a check. Add tests for Choices per view and Links for an ordering; verify they pass.
- [ ] 2.3 Boost the ordering links as the filter links are, with `hx-push-url="true"`. Extend `TestBoostedForms` and the htmx attribute allow-list test; verify they pass.
- [ ] 2.4 Draw the Display popover on the design page from made-up data, with no links. Add the Inert display example check; verify it passes.

## 3. Documentation

- [ ] 3.1 Update `docs/design-system.md` (the Display button and its mark, the popover's sections, the ordering links in the htmx attribute list) and `docs/roadmap.md`. Hold no real task data.

## 4. Verification

- [ ] 4.1 For each added or changed test, break the behaviour it guards on a temporary copy (offer `closed` on Backlog, swap a field's own direction, keep `page` in an ordering link, sort Today after splitting in the wrong order, link a choice on the design page) and confirm the test fails; restore.
- [ ] 4.2 Run `make check` with Go's test cache on, `openspec validate add-display-popover --strict` and main-spec validation.
- [ ] 4.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark, for An ordering in a browser: the popover under its button, a choice swapping the panel and pushing the address, Back restoring the previous order, the Display mark while the ordering is not the default, and a filter chosen after an ordering keeping it.
