## Context

See proposal.md for why. The relevant code today:

- **Statuses:** `store.Statuses()` lists `open`, `waiting`, `done` and `dropped`, and the view's `status` values, the command line's `--status` and MCP's status enum all come from it. Four SQL queries name the live statuses themselves, as `IN ('open','waiting')`: the view's defaults (`views.go`), label counts (`labels.go`), project counts (`projects.go`) and `blocking` (`relations.go`).
- **Rules:** `applyIssueRules` checks the status, requires people for `waiting`, refuses a pick and a snooze in one write, and on closing clears the pick and the snooze. `UpdateIssue` clears `today_since` for `today: false` before the rules run, so the rules cannot yet tell an unpick from an issue never picked.
- **History:** every write opens a changeset (`at`, `op`, `via`, `reason`), and each record it touches gets a change whose `fields` hold `{"field": [old, new]}`. A new issue records its status as `[null, "open"]`; a status change as `["open", "done"]`. Changes are indexed by issue, and are erased only by a purge.
- **Schema:** `issues.status` carries `CHECK (status IN ('open','waiting','done','dropped'))`, which SQLite cannot alter. `0003` gave projects their colours and `0004` added a checked `revision` to issues and people, so this change's migration is `0005`. The migration runner already allows a rebuild: each step runs on one connection with foreign keys off and runs `PRAGMA foreign_key_check` before committing. `issues` uses `AUTOINCREMENT`, and is referenced by `parent_id`, `issue_people`, `issue_labels`, `links`, `comments` and `relations`; it has three indexes and no triggers.
- **Reads:** `GetIssue` returns an `IssueDetail`; the API's and MCP's detail JSON come from it. The Today page reads each pick with `GetIssue`.

## Goals / Non-Goals

**Goals:**
- One status for work in hand, whose stretches history already times.
- A Today that answers what is going on and what comes next.

**Non-Goals:**
- Ordering Next by hand, and start or done buttons on the page (`add-web-actions`).
- Totals over time, such as time per day in a Logbook. The stretches make them a read later.
- Telling the owner's work from an agent's. Each changeset records its `via`, so it can be read later if wanted.
- Stopping a forgotten doing issue automatically. Nothing runs between requests.

## Decisions

### A status, not a mark beside it

`doing` joins the statuses. It cannot be `waiting` or closed at the same time, so a status says so without a rule tying a mark to the status, and history already times every status change.

- *Alternative: a `doing_since` column, as `today_since` is.* It would make the current stretch listable and sortable, but a second field to keep in step with the status, and the past stretches would still come from history.

### Doing is a pick

Setting `doing` picks the issue for today, keeping the first pick day, and clears a snooze. A doing issue cannot be unpicked or snoozed; the refusal names `today` or `snoozed_until`. So Today is still exactly the picks, and Doing is a part of it.

`UpdateIssue` gains an explicit unpick beside the explicit pick, so the rules can refuse unpicking a doing issue rather than quietly picking it again.

- *Alternative: unpicking or snoozing a doing issue sets it back to `open`.* Quieter, but one field changing another field the caller did not name; refusing matches how a pick and a snooze in one write are refused.
- *Alternative: Today is the picks and the doing issues.* Doing would then have no pick day, and "an issue is in Today when it is picked, and in no other way" would end.

### Time read from history when an issue is read alone

`GetIssue` reads the issue's status changes in order: `json_extract(c.fields, '$.status[1]')` from its changes joined to their changesets' `at`, where the change has a status. A change into `doing` opens a stretch; the next change to anything else closes it, and so does the issue's delete, read from its `issue_deleted` change. A restore of an issue still doing opens another. A stretch still open runs to the store's clock. `IssueDetail` gains `DoingSince` (the open stretch's start, or zero) and `DoingTime` (every stretch's length summed).

Lists do not carry it: no list needs it yet, and it would cost a read of history per listed issue or a batch query. The Today page already reads each pick alone.

- *Alternative: store each stretch, or a running total, when the status changes.* Faster to read, but a second record of what history holds, which a purge or a bug could set apart.

### Live means not closed

The three SQL constants become `status NOT IN ('done','dropped')`, so a status added later is live without a hunt. The view's defaults stay an explicit list, since the returned view shows them, now `open`, `doing` and `waiting`, built from `Statuses()` less the closed ones.

### The rebuild

`0005_doing.sql` creates `issues_new` with the same columns and checks, `revision` included, the status check now including `doing`, copies every row by named column, carries the `AUTOINCREMENT` sequence across, drops `issues`, renames `issues_new` to `issues`, and recreates the three indexes.

- **The sequence.** `sqlite_sequence` holds the highest id ever given, which can be above every live id when the newest issue was purged. Copying the rows would set `issues_new`'s sequence to the highest copied id, and the purged id would be given again. The migration sets `issues_new`'s sequence from `issues`' before dropping it.
- **References.** With foreign keys off, the other tables' references keep naming `issues`, which resolves to the renamed table; the runner's foreign key check proves it before the step commits.
- *Alternative: drop the check and validate statuses only in Go.* No rebuild, but the database would stop guarding a value every query relies on.

### Command line

- `todos start <id>...` is built by `statusCmd` like `done`, `drop` and `reopen`. `reopen` sets a doing issue back to `open`; no `stop` verb, since the page is where the owner will start and stop.
- `show` adds `Doing: since <date> <time>` while doing, in local time as its other times are, and `Time doing: <h>h <m>m` when there is any, in whole minutes, as `1h 30m`, `20m` or `0m`.
- `todos today` keeps the store's order: `fix-today-pick-day` is changing its requirement, and the status column already says `doing`.

### HTTP API and MCP

The detail JSON gains `doing_since` (RFC 3339 or null) and `doing_seconds` (whole seconds). MCP's `get_todo` answers the same JSON. The status descriptions on `add_todo` and `update_todo` say that `doing` picks the issue for today. The instructions change three phrases: "the open, doing and waiting issues", the search for an existing item's "status is_any [open, doing, waiting, done, dropped]", and "Pick an item for today with today, or set it doing, only when the owner asks". They go from 1,910 bytes to about 1,943, under the 2 KB the test holds them to.

### Today page

Each row knows whether its issue is doing, and `todayData` gives the picks of `Doing` and `Next` from its list, each in the store's order, and the `today` organism draws a heading for each group only when something is doing: `today__group` holding an `h2.today__heading` and the group's `ol.today__list`. A doing row's details start with `doing since 09:12`, or `doing since 2026-10-25 16:10` when it began before today, in the server's local time, as plain detail text. The design system says a row's state is said in its details, and gives no colour to doing; whether it should have one is for the visual design under Later.

The design page gains two rows (doing since today, doing since an earlier day) and a Today panel with picks doing and next.

## Risks / Trade-offs

- [Time doing is wall clock, not effort: an issue left doing overnight counts the night] → The page shows a stretch begun on an earlier day with its date, so it is seen and set right. Totals are left for later, when this can be judged on real data.
- [Several issues doing at once each count in full] → Kept: it is how the day went. A total per day would have to say so.
- [Running binaries older than this change] → An older binary refuses the upgraded database as `upgrade_needed` when it next opens it; one already running keeps its connection and refuses to update a doing issue, whose status it does not know. Restart `todos serve` and start new sessions after upgrading, as after `add-today`.
- [The rebuild runs on real data on first open] → `TestOlderDatabase` upgrades a version 1 database through `0005`. Before the first open, the real database is copied and the copy upgraded and compared, as was done for `0002`.
- [`fix-today-pick-day` is open too] → The two change different requirements and different code (`todos today`'s pick day, and the Today page and statuses here), so they apply in either order.

## Migration Plan

`0005` upgrades the database on first open by the new binary; an older binary then refuses it. Rolling back means restoring the database copied before the upgrade, since a database holding `doing` issues cannot go back to four statuses.

## Tests

Following `docs/testing.md`, each behaviour is tested once, in the layer that owns it.

**Store** (`internal/store`, over a temporary database and the test clock):
- **New:** `TestDoing` with Doing's rule scenarios: starting picks, keeps the first pick, unsnoozes; unpicking and snoozing a doing issue refused, naming the field; pausing keeps the pick; and `TestTimeDoing` with its time scenarios: over several stretches, doing now, added as doing, never doing.
- **Extended:** `TestOlderDatabase` upgrades through `0005`: every column of every row unchanged, revisions included, ids kept, and an issue added after the upgrade does not get a purged newest id. The invariants under random writes gain "a doing issue is picked, not snoozed and not closed", with `doing` among the statuses the writes choose.
- **Live statuses:** the default list returns a doing issue; Doing blocker; Marking a doing issue a duplicate; label Counts with a doing issue; Doing counts as open for a project. One test each, since each is its own query.

**Command line:** Start (`todos start` on an unpicked open issue), and Time doing on `todos show` with a fixed clock. `--status doing` is the store's value list and is not tested again.

**HTTP API:** Time doing on `GET /api/issues/{id}`, the JSON names and units. MCP answers the same JSON, so it is not tested again; the Pick rule test now looks for `doing`.

**Pages:** Doing first, Doing since an earlier day and Nothing doing on Today; Every state on one page gains the two doing rows and the panel with doing and next.
