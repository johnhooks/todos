## 1. Parameters

- [x] 1.1 Add the properties table to `internal/web` (word, name, views offering it, views showing it by default) and read `props` with the other parameters, rejecting through `errs.Field` and `refuse`. Add a table test through the pages for Bad properties; verify it passes.
- [x] 1.2 Add `subissues` and `snoozed` with each view's default: move snoozed from Backlog's and Someday's locked filters to their defaults and Issues' locked "snoozed or not" to its default, drop the snoozed test from `holds`, and check the toggle in effect beside `allows`. Add tests for Top-level work only, Snoozed on Backlog, Snoozed hidden on Issues, Snoozed is a default and Bad toggle; verify they pass, and that the existing view membership tests in `work_lists_test.go` and `filters_test.go` still pass unchanged. Snoozed is a default is the Snoozed on Backlog subtest, which requests both addresses.
- [x] 1.3 Keep `props`, `subissues` and `snoozed` in every link the header and paging draw, and in the search form's hidden fields. Add a test for Links keep a toggle (and `props` beside it) on `/backlog?subissues=hide&priority=high`; verify it fails if a link drops either.

## 2. Rows

- [x] 2.1 Draw rows from the properties in effect: the id, glyphs, links and notes skipped when off, `details` skipping a detail that is off, and the new details appended in the table's order with their wording from `design.md`. Move Blocks from the view's flag to the property. Add tests for A property turned off, A property turned on and Closed only on Issues; verify they pass.
- [x] 2.2 Verify Defaults draw rows as before by the existing row tests (`today_test.go`, `work_lists_test.go`, `status_test.go`, `priority_test.go`) passing unchanged; add no test of it.

## 3. Popover

- [x] 3.1 Try the toggle rows with their switches and the Display properties chips as `experiment_display_properties.templ` on real rows, in light and dark at desktop width and at 360 CSS pixels, and check it in a browser before the stylesheet is final. Deleted once promoted, as `docs/design-system.md` asks.
- [x] 3.2 Add the toggle rows and the chips to the Display popover, each a boosted link built from the request's parameters, its state in its name and its edge or knob, and the Display button's mark covering toggles and properties. Add tests for A chip's link and Back to the defaults, and extend the htmx allow-list and push tests for the new links; verify they pass.
- [x] 3.3 Draw the toggles and chips in the design page's Display example without links. Extend the inert display example check for Inert properties example; verify it passes.
- [x] 3.4 End the Display popover with a Reset link while the display differs from the view's defaults, dropping the display parameters and `page` and keeping the filters and search, boosted as the other choices; drawn as text on the design page. Add tests for Back to the default display and Nothing to reset, and extend the htmx allow-list and push tests; verify they pass.

## 4. Documentation

- [x] 4.1 Update `docs/design-system.md` (the popover's sections, switches, property chips, `props` and the toggles among the parameters links keep) and `docs/roadmap.md`. Hold no real task data.

## 5. Verification

- [x] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (offer Closed on Backlog, keep a property that is off, drop `props` from a link, lock snoozed again, keep `page` in a chip link, link a chip on the design page) and confirm the test fails; restore.
- [x] 5.2 Run `make check` with Go's test cache on, `openspec validate add-display-properties --strict` and main-spec validation.
- [x] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark, for A chip in a browser and the switches: the panel and header swap, the address follows, Back restores, and the Display popover stays open with focus on the chip or switch.
