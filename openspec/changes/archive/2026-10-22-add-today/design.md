## Context

See proposal.md for why. The relevant code today:

- **Schema:** `issues.snoozed_until` is a nullable date. The schema is one `0001_initial.sql` at version 1, and the list now holds real items, so this is the first change that adds a migration (`0002`) instead of editing `0001`. `open` runs each embedded step in its own transaction and sets `user_version`. A binary refuses a database at a higher version with `upgrade_needed`.
- **Store:**
  - `issueRow` is the comparable stored form. `UpdateIssue` and `saveIssue` diff it through `fields()`, which `TestFieldListsMatchColumns` keeps in step with the table's columns.
  - `applyIssueRules` holds the status and snooze rules. `explicit` records the fields a caller set, for rules that treat a given value differently from one carried over.
  - Closing already clears `snoozed_until`.
- **Command line:** `statusCmd` changes issues through `eachIssue`, which does each id in its own write, prints what changed and reports each failure. `listPage` prints issues through `issueLister`, and `query.EveryMatch` lists without paging.
- **HTTP API and MCP:**
  - Issue bodies decode with `optional[T]`, which tells an absent key from null.
  - The MCP tools build `store.NewIssue` and `store.IssuePatch` directly.
  - The instructions must stay under 2 KB (`server_test.go`).

## Goals / Non-Goals

**Goals:**
- One rule, in the store, for how a pick sits with snoozing and closing, applied the same from every entry point.
- Today as one filter the store answers, so the command line, MCP and later a web page all ask the same question.

**Non-Goals:**
- **Someday,** and due or snoozed issues counting as Today. Both were part of the first draft. They were cut to keep Today to what the owner picked, and to avoid a new hide-by-default filter that every "all live issues" view would have to undo. Someday is an option under "Later" on the roadmap.
- Estimates and a record of time spent, also under "Later".
- Ordering within Today, or a plan that resets each morning.

## Decisions

### One date column beside `snoozed_until`

```sql
-- 0002_today.sql
ALTER TABLE issues ADD COLUMN today_since TEXT;
```

The column holds the local date of the pick, or null. Re-picking keeps the first date, so a pick that carries over says since when, and history records the day as the value. A boolean would lose that day, and showing carry-over would then need a history read on every list. `ADD COLUMN` keeps every row and needs no table rebuild, so the migration cannot lose data.

### A boolean in, a date out

Writes take `today` as a boolean: `true` picks, keeping the date if already picked, and `false` unpicks. Reads return `today_since`. This follows `status` in and `closed_at` out. Null is refused in the HTTP API and MCP, since `false` already unpicks.

### The rule lives in `applyIssueRules`

`explicit` gains `today`, and `applyIssueRules` takes the local date, from `s.today()`, beside `now`. `dropDuplicate` passes it through too. The rules run in this order:

1. A write that picks and snoozes at once is refused, naming `today`.
2. For a closed status, a pick given by this write is refused, as a snooze is; otherwise the pick and the snooze are both cleared.
3. A pick sets `today_since` (kept if set) and clears the snooze.
4. A snooze date clears the pick.

An unpick (`false`) clears `today_since` before the rules run.

### `today` in the issue view

`today` takes `is`, on `i.today_since IS [NOT] NULL`. The defaults are unchanged. Today has no sort of its own, and the default priority sort suits it.

### `todos today` lists, `edit` picks

`todos today` lists and does nothing else. It goes through `listPage` with the one filter and `PerPage: query.EveryMatch`, and is never paged, because a Today that long is a plan gone wrong.

Picking is a field of the issue, as it is in the store, the HTTP API and MCP:
- `add --today` picks a new issue;
- `edit --today` picks one, and `edit --today=false` unpicks it.

This keeps one command from both listing and changing. The cost is that each `edit` picks one issue, where a command taking several ids could pick a morning's worth at once.

Rows show `picked 2026-10-23`, and `show` shows `Today: since 2026-10-23`.

### MCP

`add_todo` and `update_todo` gain `today` as a boolean, without a null type, and `list_todos` names the field. The instructions gain one sentence: pick an item for today with `today` only when the owner asks.

## Risks / Trade-offs

- **[A binary built before this change opens an upgraded database]** It refuses with `upgrade_needed`. Sessions already running keep the connection they opened, and their writes name columns, so they keep working. A snooze or a close written by an old binary would not clear a pick, though, and a pick left on a closed issue would come back if it were reopened. → Rebuild, then restart running sessions right away.
- **[A pick carries over indefinitely]** → The pick date shows on every row, so a stale pick stands out. History records each pick, so carry-over can be counted later without a schema change.
- **[The instructions are nearly full]** At about 1.9 KB of 2 KB, the next rule needs room made first.

## Migration Plan

`0002` runs on first open by the new binary, inside the upgrade transaction, adding a null column to every issue. Existing issues are unpicked. It was tried on a backup of the real database before the change landed, and every issue came through unchanged. Rolling back means reverting the commit and dropping the column by hand, or restoring a copy of the database.

## Tests

Following `docs/testing.md`, each behaviour is tested in the layer that owns it.

**Store** owns the rules:
- **New tests:**
  - every scenario of Today that a write decides, and Closing a picked issue;
  - Today's list, with an issue due today left out, and Carried over and Unpicking as listed;
  - Closing a picked issue in history;
  - Older database, upgrading a database built from `0001` alone;
  - invariants under random writes: no issue both picked and snoozed, and no closed issue picked;
  - the contract steps that hold the client to the store.
- **Kept in step:** `TestFieldListsMatchColumns` holds the column to `fields()`.

**Command line:** What today holds, Every pick on one page, Today only lists, Carried over and Add for today; Picking an issue, Unpicking an issue and Picking a closed issue through `edit`. The help row lists `today`. Date checks accept the day before or after the write, so they cannot fail at midnight.

**HTTP API:** Picking with a patch and Null for today, for decoding. The Adding an issue response test checks `today_since`.

**MCP:**
- **New tests:** Added for today, Picked from the time read, and Pick rule sent.
- **Not a new test:** the existing "fields named in the description" test covers `today` being accepted, and the store test covers what Today holds.
