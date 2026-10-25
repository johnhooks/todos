## 1. Schema

- [ ] 1.1 Add `migrations/0005_doing.sql`: rebuild `issues` with `doing` in the status check and the `revision` column with its check, copying every row by named column, carrying the `AUTOINCREMENT` sequence across, and recreating the three indexes. Extend `TestOlderDatabase` through `0005`: every column of every row unchanged, revisions included, ids kept, and a new issue not given a purged newest id. Verify it fails when the sequence is not carried across

## 2. Store

- [ ] 2.1 Add `StatusDoing` to `Statuses()`, and make the view's defaults `open`, `doing` and `waiting`, built from the statuses that are not closed. Verify Default list returns a doing issue, and fails when the defaults leave it out
- [ ] 2.2 Write the live statuses in label counts, project counts and `blocking` as not closed. Verify label Counts, Doing counts as open and Doing blocker, each failing when its query is put back
- [ ] 2.3 Apply Doing's rules in `applyIssueRules`, with an explicit unpick in `explicit`: setting `doing` picks for today keeping the first day and clears a snooze; unpicking or snoozing a doing issue is refused naming `today` or `snoozed_until`. Verify `TestDoing`'s rule scenarios, and Marking a doing issue a duplicate
- [ ] 2.4 Read time doing from history in `GetIssue` into `IssueDetail.DoingSince` and `DoingTime`. Verify `TestDoing`'s time scenarios with the test clock: several stretches, doing now, added as doing, never doing
- [ ] 2.5 Add "a doing issue is picked, not snoozed and not closed" to the invariants under random writes, with `doing` among the statuses chosen. Verify it fails when starting stops picking

## 3. Command line

- [ ] 3.1 Add `todos start` through `statusCmd`, and update the comment that lists what it builds. Verify Start
- [ ] 3.2 Show `Doing: since <time>` and `Time doing: <h>h <m>m` on `todos show`, the date added when the stretch began before today. Verify Time doing with a fixed clock

## 4. HTTP API and MCP

- [ ] 4.1 Add `doing_since` and `doing_seconds` to the detail JSON. Verify Time doing on `GET /api/issues/{id}`
- [ ] 4.2 Say that `doing` picks for today in the status descriptions of `add_todo` and `update_todo`, and change the instructions' three phrases. Verify the Pick rule test finds `doing`, and that the instructions stay under 2 KB

## 5. Pages

- [ ] 5.1 Split Today into Doing and Next when anything is doing, with a heading for each group that has issues, and start a doing row's details with since when it has been doing. Verify Doing first, Doing since an earlier day and Nothing doing
- [ ] 5.2 Add the two doing rows and the Today panel with doing and next to the design page, with their rules in `site.css` naming only roles and sizes. Verify Every state on one page finds them, and check `/design` and Today in headless Chrome in light and dark

## 6. Docs and wrap up

- [ ] 6.1 Update `docs/design-system.md` (the Today panel's groups and the doing detail), the README's commands, and `docs/roadmap.md`: an `add-doing` row in the Web phase, and the Later note on estimates and a time log rewritten as totals read from doing's stretches. Verify no doc still lists four statuses
- [ ] 6.2 Run `make check`. Copy the real database, upgrade the copy with the new binary, and compare every issue before and after, ids included
