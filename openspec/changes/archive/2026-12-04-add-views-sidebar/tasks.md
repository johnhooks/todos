## 1. View definitions

- [x] 1.1 Add the view definition and the ordered slice of Today, Backlog, Someday and Issues to `internal/web`, each with its locked filters, default filters, the predicate that mirrors them, whether it pages and offers controls, and whether its rows show `blocks` targets. Move `workList`, `readWorkSelection` and the recheck in `work_lists.go` onto the definition looked up by path, with no path branches left. Verify `TestWorkLists`, `TestWorkListPaging`, `TestWorkListChangedAfterList` and `TestToday` pass unchanged.
- [x] 1.2 Make `returnPath` accept the path of any view, with or without a query, and nothing else. Extend the Nowhere else to go case in `TestPickActions` with `/issues?q=x` kept and a look-alike such as `/issuesx` sent to `/today`; verify it passes.

## 2. Issues view

- [x] 2.1 Register `GET /issues` with the Issues definition (status open, doing, waiting or someday; snoozed either way; not deleted) and the heading "Issues". Add an Issues case to `TestWorkLists` for Issues membership and Waiting without a pick is found, listing an issue of every status, a snoozed one and a deleted one; verify it passes.
- [x] 2.2 Add an Issues case to `TestPickActionsOnRows` for Actions follow each issue's state (open offers pick, picked offers unpick, doing and someday neither, every row with its priority button and status menu), and to `TestPickActions` for An action returns to Issues; verify both pass.
- [x] 2.3 Add `/issues` as a row to `TestListFragments`, `TestPanelsKeepTheirPlace` and the filtering and paging tests that range over Backlog and Someday, for Issues fragment and Issues page; verify they pass.
- [x] 2.4 Extend the Backlog and Someday membership checks in `TestWorkLists` with every filter they accept set to match an open, a waiting and a someday issue, for Locked filters hold, and add the `/issues?q=review` case for Controls only narrow; verify both pass.

## 3. Sidebar

- [x] 3.1 Render the shell menu and the narrow navigation from the view slice under the label "Views", with exactly one current destination. Update the shell tests to expect four destinations, with Issues current on `/issues?q=review&page=1`, for Navigate the lists and Navigate from a filtered list; verify they pass.
- [x] 3.2 Show Issues in the design page's shell and work-list examples, made-up data only. Update `TestWorkListDesign` and the design page checks that count destinations; verify they pass, then check `/design` and `/issues` in a browser in light and dark at desktop width and at 360 CSS pixels, for Desktop shell and Narrow shell.

## 4. Documentation

- [x] 4.1 Update `docs/design-system.md` (the menu's "Views" label and four rows) and `docs/roadmap.md` (`add-views-sidebar`, `add-filter-popover`, `add-display-popover`). Hold no real task data.

## 5. Verification

- [x] 5.1 For each added or changed test, break the behaviour it guards on a temporary copy (let a query parameter widen Backlog, drop someday or snoozed from the Issues defaults, let the predicate disagree with its filters, drop `/issues` from `returnPath`, mark two menu rows current) and confirm the test fails; restore.
- [x] 5.2 Run `make check` with Go's test cache on, `openspec validate add-views-sidebar --strict` and main-spec validation.
