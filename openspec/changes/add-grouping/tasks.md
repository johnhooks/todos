## 1. Parameters

- [ ] 1.1 Add the grouping table to `internal/web` (word, name, how an issue gives its keys, how groups are ordered) and read `group` on Backlog and Someday, refusing `group` elsewhere, `page` beside `group` and bad values through `errs.Field` and `refuse`. Add tests for Not on Issues or Today and No paging when grouped; verify they pass.
- [ ] 1.2 Keep `group` in every link the header draws and the search form, and cover them in the Display button's mark and name and in the display's Reset. Add a check for `group` beside the existing links test in `properties_test.go` and the Reset test; verify they fail if a link or the Reset keeps the wrong set.

## 2. Grouped lists

- [ ] 2.1 Read every match when grouped, put each row under its issue's group keys, order the groups by the table, and leave out empty ones; the total stays the store's count. Make `todayGroup` a shared group part with an optional count and draw the work-list panel's groups with it, offering no paging when grouped. Add tests for By priority, Every match on one page, Several labels, Waiting on and Owed to apart, and Due buckets; verify they pass, and that the existing work-list and Today tests pass unchanged.
- [ ] 2.2 Add the Grouping row and its list to the Display popover on Backlog and Someday, boosted as the ordering's are. Add a test for Grouping choices and extend the htmx allow-list and push tests; verify they pass.

## 3. Popover and pages

- [ ] 3.1 Try the grouped panel and the Grouping row as `experiment_grouping.templ` on real rows, in light and dark at desktop width and at 360 CSS pixels, and check it in a browser before the stylesheet is final. Delete it once promoted.
- [ ] 3.2 Draw a grouped Backlog panel and the Grouping row on the design page from made-up data without links. Add the Inert grouping examples check; verify it passes.

## 4. Documentation

- [ ] 4.1 Update `docs/design-system.md` (the shared group part, grouped lists without paging, the Grouping row) and `docs/roadmap.md`. Hold no real task data.

## 5. Verification

- [ ] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (offer grouping on Issues, keep paging when grouped, list a two-label issue once, put Overdue after Today, keep `group` in the Reset) and confirm the test fails; restore.
- [ ] 5.2 Run `make check` with Go's test cache on, `openspec validate add-grouping --strict` and main-spec validation.
- [ ] 5.3 Hand-check in a browser against a scratch database (`TODOS_DB` set on every call), in light and dark: choosing each grouping on Backlog, the popover staying open, Back, and a pick from a grouped view.
