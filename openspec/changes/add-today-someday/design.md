## Context

See proposal.md for why. The relevant code today:

- **Schema:** `issues.snoozed_until` is a nullable date. The schema is one `0001_initial.sql` at version 1. The list now holds real items, so this is the first change that adds a migration (`0002`) instead of editing `0001`. `open` runs each embedded step in its own transaction and sets `user_version`. A binary refuses a database at a higher version with `upgrade_needed`.
- **Store:**
  - `issueRow` is the comparable stored form. `UpdateIssue` and `saveIssue` diff it through `fields()`, which `TestFieldListsMatchColumns` keeps in step with the table's columns.
  - `applyIssueRules(old, row, isNew, exp, now)` holds the status and snooze rules. `explicit` records the fields a caller set (`waitingOn`, `snooze`), for rules that treat a given value differently from one carried over.
  - Closing already clears `snoozed_until`.
  - `issueView` builds the `snoozed` field and the defaults per read, from `s.today()`, the local date.
- **Command line:** `statusCmd` and `waitCmd` change issues through `eachIssue`, which does each id in its own write, prints what changed and reports each failure. `listPage` prints a page of issues through `issueLister`, and `query.EveryMatch` lists without paging.
- **HTTP API and MCP:**
  - Issue bodies decode into `newIssueBody` and `issuePatchBody`, where `optional[T]` tells an absent key from null.
  - `issueJSON` carries dates as strings, `due_on` and `snoozed_until` being `""` when unset.
  - The MCP tools build `store.NewIssue` and `store.IssuePatch` directly. The instructions must stay under 2 KB (`server_test.go`) and are about 1.9 KB now.

## Goals / Non-Goals

**Goals:**
- One rule, in the store, for how a pick, a Someday mark and a snooze exclude each other, applied the same from every entry point.
- A Today view the store can answer in one filter, so the command line, MCP and later the web page all ask the same question.
- Keep the update path as it is: one comparable row, one diff, one `issue_updated` change per write.

**Non-Goals:**
- Estimates and a record of time spent. They are an option under "Later" on the roadmap.
- An evening section, reordering within Today, or a per-day plan that resets each morning.
- A command-line flag on `list` for Today or Someday. `todos today`, `todos someday` and `--view` cover them.
- Cascading a pick from a parent to its sub-issues; statuses do not cascade either.

## Decisions

### Two date columns beside `snoozed_until`

```sql
-- 0002_today_someday.sql
ALTER TABLE issues ADD COLUMN today_since TEXT;
ALTER TABLE issues ADD COLUMN someday_since TEXT;
```

Each holds the local date it was set, or null. Picked means `today_since` is set, and set aside means `someday_since` is set. Re-picking keeps the first date, so a pick that carries over says since when, and history records the day as the value.

Alternatives considered:
- **A single `when` column, as Things models it,** holding today, someday or a date. That would replace `snoozed_until` and its name in every layer, for no change in what an issue can say.
- **Booleans.** They would lose the day a pick was made. Showing carry-over would then need a history read on every list.

`ADD COLUMN` keeps every row and needs no table rebuild, so the migration cannot lose data. The header of `0001_initial.sql` and the roadmap's working rule change to say that each schema change is now a new migration that keeps the data.

### Booleans in, dates out

Writes take `today` and `someday` as booleans: `true` sets the mark, keeping its date if already set, and `false` clears it. Reads return `today_since` and `someday_since` as dates. This follows `status` in and `closed_at` out: the caller says what it wants, and the store records when. Null is refused for both in the HTTP API and MCP, since `false` already clears.

In Go:
- `NewIssue` gains `Today` and `Someday` (`bool`);
- `IssuePatch` gains `Today` and `Someday` (`*bool`);
- `Issue` gains `TodaySince` and `SomedaySince` (`string`, like `DueOn`);
- `issueRow` gains `TodaySince` and `SomedaySince`.

### The exclusion rule lives in `applyIssueRules`

`explicit` gains `today` and `someday`, true when the write sets the mark. `applyIssueRules` also takes the local date, from `s.today()`, beside `now`. The rules run in this order:

1. **More than one requested.** A write that sets more than one of a pick, a Someday mark and a snooze date is refused as `invalid`, naming `today` if it picks, otherwise `someday`.
2. **Closed issues.** For a closed status:
   - a pick or a Someday mark given by this write is refused, naming its field, as a snooze is today;
   - otherwise all three are cleared.
3. **A pick:** sets `TodaySince` (kept if set) and clears the Someday mark and the snooze.
4. **A Someday mark:** sets `SomedaySince` (kept if set) and clears the pick and the snooze.
5. **A snooze date:** clears the pick and the Someday mark.
6. **`false` for either:** clears that mark.

Step 2 comes after step 1, so a closed issue given two marks fails on the first rule it breaks. Reopening restores nothing, because closing cleared the marks.

Alternative: clear the other marks in each entry point. That would repeat the rule in the command line, the HTTP API and MCP, and the next client would get it wrong.

### `today` and `someday` in the issue view

`today` takes `is`, and its `Where` is built in `issueView` with the local date:

```sql
(i.today_since IS NOT NULL OR COALESCE(i.due_on <= ?, 0) OR COALESCE(i.snoozed_until = ?, 0))
```

The `COALESCE`s keep `today` `is` false true for an issue with no dates: without them, `NOT (NULL OR NULL OR 0)` is null and would drop it.

`someday` takes `is` and `is_any`, as `snoozed` does, on `i.someday_since IS [NOT] NULL`. The defaults gain `someday` `is` false. A view with `deleted` `is` true still gets none, as `listsDeleted` already decides.

Today has no sort of its own. The default priority sort puts urgent first, then by due date, which suits a day's list.

### Commands beside `done` and `drop`

`todos today`, `todos someday` and `todos anytime` sit in `status.go`.
- **Given ids,** each runs `eachIssue` with an `IssuePatch`: `Today: true`, `Someday: true`, or both `false` for `anytime`.
- **Given none,** `today` and `someday` list through `listPage` with a view holding the one filter and `PerPage: query.EveryMatch`. They print what `todos list` prints, and its JSON with `--json`.
- **`anytime` without ids** is a usage error.

`add` gains `--today` and `--someday`. The issue's text gains, in the row details and in `show`:
- `picked 2026-10-23`, or `today since 2026-10-23` in `show`, for a pick;
- `someday` for an issue set aside.

### MCP: arguments and one sentence of instructions

`add_todo` and `update_todo` gain `today` and `someday` as booleans, without the null type `updateTodoSchema` gives the fields null clears. `list_todos` names both fields in its description, through `issueFields`.

The instructions gain one clause: pick with `today`, or set aside with `someday`, only when the owner asks. If that takes them past 2 KB, a nearby sentence is tightened rather than the limit raised.

## Risks / Trade-offs

- **[A binary built before this change opens an upgraded database]** It refuses with `upgrade_needed`. Sessions already running keep the connection they opened, and their writes name columns, so they keep working. A snooze written by an old binary would not clear a pick, though. → Rebuild, then restart running sessions, as the README says for any build. The stdio server is relaunched with each new session.
- **[Overdue items pile up in Today]** Anything past due stays in Today until it is closed or its date moves. → That is the point of a due date. `todos today` shows why each issue is there (picked, due or snoozed), so a stale due date is easy to spot and clear.
- **[A pick carries over indefinitely]** → Showing the pick date makes a stale pick visible. History records each pick, so carry-over can be counted later without any schema change.
- **[A Someday item with a due date passes it unseen]** The `someday` default hides it, even from Today. → Setting aside means "not now", so that is intended. `todos someday` lists the set-aside items with their dates.

## Migration Plan

`0002` runs on first open by the new binary, inside the upgrade transaction, adding two null columns to every issue. Nothing else changes, so existing issues are unpicked and not set aside. Rolling back means reverting the commit and dropping the columns by hand, or restoring a copy of the database. A binary from before the change will not open an upgraded file.

## Tests

Following `docs/testing.md`, each behaviour is tested in the layer that owns it.

**Store** (`internal/store`)
- **New tests:**
  - every scenario of Today, Someday and When an issue is for;
  - Closing a picked issue, under Closing and reopening;
  - Today's list and the Someday default, under Reading issues, including an undated issue matching `today` `is` false;
  - Closing a picked issue in history;
  - the Older database scenario against the real `0002`: a database built from `0001` alone, holding an issue, opened with the embedded migrations, leaves the issue unchanged and unpicked.
- **Existing tests updated:** the Defaults shown and Default list tests gain the `someday` default.
- **Kept in step:** `TestFieldListsMatchColumns` holds the new columns to `fields()`.

**Command line** (`internal/cli`), its commands and output:
- **New tests:**
  - Picking two issues, Setting aside, Back to the list, and Picking a closed issue, the last for the failure report;
  - What today holds, with one picked and one plain issue only (due dates belong to the store);
  - Carried over, for the pick date in the output;
  - Add for today.
- **Existing tests updated:**
  - Default list and Everything live, for Someday;
  - the help row, with the three new commands.

**HTTP API:** Picking with a patch and Null for today, for decoding. The Adding an issue response test checks the two empty dates.

**MCP:**
- **New tests:** Added for today and Set aside from the time read, for the arguments reaching the store; Pick rule sent.
- **Not a new test:** the existing "fields named in the description" test covers `today` and `someday` being accepted. The store test covers what Today holds, so MCP's Today's list scenario needs no test of its own.
