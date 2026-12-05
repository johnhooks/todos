## 1. Parameters

- [x] 1.1 Add the table of fields to `internal/web` (parameter, name, one or many values, how values are listed, how they become store filters, with due's presets on the server's day) and the parameters each view definition offers. Replace the `q`, `project` and `person` reading in `work_lists.go` with a parser over the view's offered fields that rejects through `errs.Field` and `refuse`. Add a table test through the pages for Several fields, One person, Not offered here, Bad values and A filter that matches nothing; verify it passes.
- [x] 1.2 Accept `all` on a defaulted field and let a parameter replace the default. Add tests for Closed issues on Issues and Status chosen on Issues; verify they pass.
- [x] 1.3 Read the same parameters in Today's handler with its locked filter, keep the Doing and Next split over the matches, count the matches and reject `page`. Add a test for Doing only; verify it and `TestToday` pass.

## 2. View header

- [x] 2.1 Add the view header part (`id="view-header"`: a header bar with the view's name and, on Today, the day; a tools row with the search box on the left and room for chips, Reset and the Filter button) above the panel on Today, Backlog, Someday and Issues, and reduce the panel's bar to its count. Add the header after the panel with `hx-swap-oob="true"` in every list fragment. Add tests for Header above the panel, An empty tools row and The header follows the panel, and update `TestListFragments` (Panel only, the exact tail after the panel) and the heading checks; verify they pass.

## 3. Popover and chips

- [x] 3.1 Try the Filter button, the field popover, a submenu and chips as `experiment_filters.templ` on real rows, in light and dark at desktop width and at 360 CSS pixels, and check the nesting and anchoring in a browser before the stylesheet is final. Deleted once promoted, as `docs/design-system.md` asks.
- [x] 3.2 Add the popover and submenu parts with links built from the parsed filters (sorted keys, `page` dropped, `q` kept), the current values marked with `aria-current` and a check, and every project, person and label listed. Add tests for Fields per view, A value toggles, One value replaces another and Every person; verify they pass.
- [x] 3.3 Add the chips with remove links (`all` for a defaulted field), deleted and missing records named, and Reset when the filters differ from the defaults. Add tests for Chips on Backlog, The default chip on Issues and No locked chips; verify they pass.
- [x] 3.4 Replace the Search, Project and Person form with the header's search box and the popover. Update the filtering and paging tests for Combined filters, Selector options beyond the default page and Missing selection and empty page, and add Searching keeps the filters; verify `TestWorkLists`, `TestWorkListInputs`, `TestWorkListPaging` and `TestWorkListOptions` pass.

## 4. In place

- [x] 4.1 Boost the value, chip and Reset links with the pick forms' attributes and `hx-push-url="true"`. Extend `TestBoostedForms` and the htmx attribute allow-list test with the filter links; verify they pass.
- [x] 4.2 Draw the popover, a submenu and chips on the design page from made-up data, with no links. Add the Inert examples check to the design page test; verify it passes.

## 5. Documentation

- [x] 5.1 Update `docs/design-system.md` (the filter popover and submenu, chips, the new boosted links that push the address, the htmx attribute list) and `docs/roadmap.md`. Hold no real task data.

## 6. Verification

- [x] 6.1 For each added or changed test, break the behaviour it guards on a temporary copy (accept a parameter the view does not offer, let `all` sit beside a status, keep `page` in a value link, show a locked filter as a chip, let Today page, link a value on the design page) and confirm the test fails; restore.
- [x] 6.2 Run `make check` with Go's test cache on, `openspec validate add-filter-popover --strict` and main-spec validation.
- [x] 6.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark, for A filter in a browser: a submenu opening beside its field and below it at 360 CSS pixels, a value swapping the panel and pushing the address, Back restoring the previous list, focus and the announcement after each swap, a chip's removal, and Reset.
