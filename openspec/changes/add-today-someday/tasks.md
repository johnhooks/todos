## 1. Schema

- [ ] 1.1 Add `internal/store/migrations/0002_today_someday.sql` adding `today_since` and `someday_since` to `issues`, and change the header of `0001_initial.sql` to say each schema change is now a new migration that keeps the data (design: two date columns beside `snoozed_until`); verify the Older database scenario with a new store test: a database built from `0001` alone, holding an issue with every field set, opened with the embedded migrations, is at version 2 with the issue unchanged and unpicked. The test must fail when `0002` rebuilds `issues` without copying its rows

## 2. Store writes

- [ ] 2.1 Add `Today` and `Someday` to `NewIssue` and `IssuePatch`, `TodaySince` and `SomedaySince` to `Issue` and `issueRow`, read and write both columns in `loadIssueRow`, `AddIssue`, `saveIssue` and `scanIssue`, and add both to `issueRow.fields()`; verify it compiles and `TestFieldListsMatchColumns` passes, which fails if either column is left out of `fields()`
- [ ] 2.2 In `applyIssueRules`, taking the local date, apply the rules in the order the design gives (refuse two marks at once; refuse or clear on a closed status; a pick or a Someday mark keeps its first date and clears the others; a snooze clears both; `false` clears its mark); verify every scenario of Today, Someday and When an issue is for that a write decides, and Closing a picked issue, in new cases beside `TestStatusRules` and `TestPriorityPeopleAndDates`
- [ ] 2.3 Add to `checkInvariants` in `invariants_test.go`: no issue is more than one of picked, set aside and snoozed, and no closed issue is any of them; verify `TestInvariantsUnderRandomWrites` passes with picks and Someday marks among its random writes, and fails when snoozing stops clearing a pick
- [ ] 2.4 Verify Closing a picked issue in `history_test.go`: the changeset records `today_since` from the pick date to empty beside the status change

## 3. Store view

- [ ] 3.1 Add the `today` field (`is`, with the `COALESCE`d expression over `today_since`, `due_on` and `snoozed_until`) and the `someday` field (`is`, `is_any`) to `issueView`, and `someday` `is` false to its defaults; verify in `views_test.go`:
  - Due and overdue, Snooze ending today, Carried over and Unpicking;
  - Today's list, plus an issue with no dates returned for `today` `is` false;
  - Set aside, Asking for Someday and Brought back;
  - the Default list scenario.
- [ ] 3.2 Add `today` and `someday` to the field list of `query_fuzz_test.go`; verify the fuzz seeds pass
- [ ] 3.3 Update the Defaults shown checks that pin the issue defaults, in `internal/store` and `internal/mcpserver/issues_test.go` ("default list"), to include `someday`; verify each fails if the default is dropped

## 4. HTTP API

- [ ] 4.1 Add `today` and `someday` (`optional[bool]`, null refused) to `newIssueBody` and `issuePatchBody`, `today_since` and `someday_since` to `issueJSON`, and both directions to the client; verify Picking with a patch and Null for today in `internal/httpapi/issues_test.go`, the two empty dates in the Adding an issue response test, and the client contract test round-tripping a picked issue

## 5. Command line

- [ ] 5.1 Add `todos today`, `todos someday` and `todos anytime` to `status.go`. Given ids, each patches through `eachIssue`; without ids, `today` and `someday` list through `listPage` with their one filter and `query.EveryMatch`, and `anytime` is a usage error. Add all three to the root command. Verify in `internal/cli/issues_test.go`, which also run against a server under `make check`:
  - Picking two issues, Setting aside, Back to the list, and Picking a closed issue;
  - What today holds, with one picked and one plain issue;
  - the three new commands in the help row of `cli_test.go`.
- [ ] 5.2 Add `--today` and `--someday` to `add`, and show the pick or the Someday mark in issue rows and in `show`; verify Add for today and Carried over, the latter checking the pick date in `todos today`'s output
- [ ] 5.3 Update the Default list and Everything live tests for Someday; verify each fails when `list` or `--all` ignores the `someday` filter

## 6. MCP

- [ ] 6.1 Add `today` and `someday` (booleans, not nullable) to `add_todo` and `update_todo`, and to `issueFields` with sample values in "fields named in the description"; verify Added for today and Set aside from the time read in `internal/mcpserver/issues_test.go`, and that the fields test passes
- [ ] 6.2 Add the pick rule to the instructions, keeping them under 2 KB; verify Pick rule sent in `server_test.go`, and the existing size check

## 7. Wrap up

- [ ] 7.1 Document `todos today`, `todos someday`, `todos anytime`, `--today` and `--someday`, and the MCP arguments, in `README.md`. In `docs/roadmap.md`, rewrite the working rule on schema changes and mark the change. Verify they read correctly
- [ ] 7.2 Run `make check`; verify it passes. Build the binary and try it on a scratch database (`TODOS_DB` set inline): pick, list Today, set aside, and bring back. Open a copy of the real database to confirm the upgrade keeps every issue
