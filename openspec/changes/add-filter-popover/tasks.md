## 1. Parameters

- [ ] 1.1 Add the table of fields to `internal/web` (parameter, name, one or many values, how values are listed, how they become store filters, with due's presets on the server's day) and the parameters each view definition offers. Replace the `q`, `project` and `person` reading in `work_lists.go` with a parser over the view's offered fields that rejects through `errs.Field` and `refuse`. Add a table test through the pages for Several fields, One person, Not offered here, Bad values and A filter that matches nothing; verify it passes.
- [ ] 1.2 Accept `all` on a defaulted field and let a parameter replace the default. Add tests for Closed issues on Issues and Status chosen on Issues; verify they pass.
- [ ] 1.3 Read the same parameters in Today's handler with its locked filter, keep the Doing and Next split over the matches, count the matches and reject `page`. Add a test for Doing only; verify it and `TestToday` pass.

## 2. Popover and chips

- [ ] 2.1 Try the Filter button, the field popover, a submenu and chips as `experiment_filters.templ` on real rows, in light and dark at desktop width and at 360 CSS pixels, and check the nesting and anchoring in a browser before the stylesheet is final.
- [ ] 2.2 Add the popover and submenu parts with links built from the parsed filters (sorted keys, `page` dropped, `q` kept), the current values marked with `aria-current` and a check, and every project, person and label listed. Add tests for Fields per view, A value toggles, One value replaces another and Every person; verify they pass.
- [ ] 2.3 Add the chips with remove links (`all` for a defaulted field), deleted and missing records named, and Reset when the filters differ from the defaults. Add tests for Chips on Backlog, The default chip on Issues and No locked chips; verify they pass.
- [ ] 2.4 Replace the Search, Project and Person form with the bar's search box and the popover. Update the filtering and paging tests for Combined filters, Selector options beyond the default page and Missing selection and empty page, and add Searching keeps the filters; verify `TestWorkLists`, `TestWorkListInputs`, `TestWorkListPaging` and `TestWorkListOptions` pass.

## 3. In place

- [ ] 3.1 Boost the value, chip and Reset links with the pick forms' attributes and `hx-push-url="true"`. Extend `TestBoostedForms` and the htmx attribute allow-list test with the filter links; verify they pass.
- [ ] 3.2 Draw the popover, a submenu and chips on the design page from made-up data, with no links. Add the Inert examples check to the design page test; verify it passes.

## 4. Documentation

- [ ] 4.1 Update `docs/design-system.md` (the filter popover and submenu, chips, the new boosted links that push the address, the htmx attribute list) and `docs/roadmap.md`. Hold no real task data.

## 5. Verification

- [ ] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (accept a parameter the view does not offer, let `all` sit beside a status, keep `page` in a value link, show a locked filter as a chip, let Today page, link a value on the design page) and confirm the test fails; restore.
- [ ] 5.2 Run `make check` with Go's test cache on, `openspec validate add-filter-popover --strict` and main-spec validation.
- [ ] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark, for A filter in a browser: a submenu opening beside its field and below it at 360 CSS pixels, a value swapping the panel and pushing the address, Back restoring the previous list, focus and the announcement after each swap, a chip's removal, and Reset.
