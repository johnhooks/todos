## 1. Schema

- [x] 1.1 Add `internal/store/migrations/0002_today.sql` adding `today_since` to `issues`, and change the header of `0001_initial.sql` to say each schema change is now a new migration that keeps the data; verify Older database with `TestOlderDatabase`: a database built from `0001` alone, holding issues with every field set, is upgraded with every issue unchanged and unpicked. It fails when `0002` drops or rewrites rows

## 2. Store writes

- [x] 2.1 Add `Today` to `NewIssue` and `IssuePatch`, `TodaySince` to `Issue` and `issueRow`, read and write the column in `loadIssueRow`, `AddIssue`, `saveIssue` and `scanIssue`, and add it to `issueRow.fields()`; verify `TestFieldListsMatchColumns`, which fails if the column is left out of `fields()`
- [x] 2.2 In `applyIssueRules`, taking the local date: refuse picking and snoozing at once, refuse picking a closed issue, clear the pick on closing, keep the first day of a pick, and let a pick and a snooze clear each other; verify every write scenario of Today and Closing a picked issue in `TestPickingForToday`
- [x] 2.3 Add to `checkInvariants`: no issue both picked and snoozed, and no closed issue picked or snoozed, with picks among the random writes; verify `TestInvariantsUnderRandomWrites` passes, and fails when snoozing stops clearing a pick
- [x] 2.4 Verify Closing a picked issue in `history_test.go`: the changeset records `today_since` from the pick date to empty beside the status change

## 3. Store view

- [x] 3.1 Add the `today` field (`is`, on `today_since`) to `issueView`; verify Today's list, Due today is not picked, Carried over and Unpicking in `TestIssueViewToday`
- [x] 3.2 Add `today` to the fields and seeds of `query_fuzz_test.go`; verify the fuzz seeds pass and a short fuzz run finds nothing

## 4. HTTP API

- [x] 4.1 Add `today` (`optional[bool]`, null refused) to `newIssueBody` and `issuePatchBody`, `today_since` to `issueJSON`, and both directions to the client; verify Picking with a patch and Null for today in `internal/httpapi/issues_test.go`, `today_since` in the Adding an issue response, and the contract steps in `TestServicesAgree` that pick, unpick and refuse picking with a snooze

## 5. Command line

- [x] 5.1 Add `todos today`, which takes no arguments and lists every pick through `listPage` with `query.EveryMatch`; verify What today holds, Every pick on one page and Today only lists in `TestToday`, which also runs against a server under `make check`, and `today` in the help row of `cli_test.go`
- [x] 5.2 Add `--today` to `add` and to `edit` (`--today=false` unpicks), and show the pick date in issue rows and in `show`; verify Add for today, Carried over, Picking an issue, Unpicking an issue and Picking a closed issue in `TestToday`. Date checks accept the day before or after the write, so they cannot fail at midnight

## 6. MCP

- [x] 6.1 Add `today` (boolean, not nullable) to `add_todo` and `update_todo`, and to `issueFields` with a sample value in "fields named in the description"; verify Added for today and Picked from the time read in `internal/mcpserver/issues_test.go`
- [x] 6.2 Add the pick rule to the instructions, keeping them under 2 KB; verify Pick rule sent in `server_test.go`, and the existing size check

## 7. Wrap up

- [x] 7.1 Document `todos today`, `--today` on `add` and `edit`, and the MCP argument in `README.md`; in `docs/roadmap.md`, rewrite the working rule on schema changes, mark the change, and add Someday as an option under "Later"; verify they read correctly
- [x] 7.2 Run `make check`; verify it passes. Try the binary on a scratch database, and upgrade a backup of the real database to confirm every issue survives
