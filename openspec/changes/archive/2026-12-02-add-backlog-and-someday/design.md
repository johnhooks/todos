## Context

See proposal.md for motivation. The app currently has five issue statuses, with Doing automatically picked for Today. `Store.UpdateIssue` owns validation, revision checks and history in one writer transaction. All interfaces use the same service. `issueView` derives default statuses from all nonclosed statuses; project and label counts likewise use SQL excluding only done/dropped. That equivalence stops being correct when an unfinished issue can be a possibility rather than current work.

The web package serves read-only Today and design/experiment pages through templ. Its content policy currently forbids form submission and scripts. It already has reusable issue rows, project colours, details and plain-text expandable notes. The query layer supports search, project/person filters, paging and totals. `GetIssue` exposes directed relations needed to show what a Someday item blocks.

## Goals / Non-Goals

**Goals:** Introduce an explicit possibility state without changing existing records or default work lists; browse Backlog and Someday through the same query semantics as other interfaces; show dependencies without implying they move automatically.

**Non-Goals:** Web writes, bulk actions, a confirmation system, automatic dependency movement, new scheduling concepts, calendar access, a general-purpose view editor, or a new frontend framework. Existing Today remains unpaged; these potentially large lists are paged.

## Decisions

### Status rather than a second commitment flag

Use `someday` in the existing status field. It is mutually exclusive with doing and waiting, and history/revisions already describe movement between statuses. A separate flag would allow confusing combinations such as doing but uncommitted. No separate table or backlog status is needed.

The Someday requirement specifies clearing pick, snooze and waiting-on on entry. Evaluate conflicts against the resulting status: explicit true Today, nonempty snooze or waiting-on values are rejected instead of silently discarded. Existing values are cleared during transition. Moving to open leaves it unpicked; explicitly promoting and picking in one patch is valid. Direct promotion to doing uses Doing's rules. Retain due dates and owed-to associations so setting an item aside does not destroy context; neither overrides its someday status or automatically promotes it. Sub-issues and dependents remain unchanged.

### Separate current work from unfinished work

Keep default status selection explicit: open, doing and waiting. Rename or replace `liveStatuses` so its name describes default/current work, rather than claiming every unfinished status belongs there. `Statuses()` still returns all six for enum validation and explicit all-status searches.

Audit each use of not-closed SQL rather than replacing every occurrence:

| Meaning | Includes someday? |
|---|---|
| Default issue lists, project/person detail work lists | No |
| Project open-work counts and label active-work counts | No; retain existing documented three-status meaning |
| Closed counts | No |
| Total sub-issue counts and full parent detail | Yes |
| Blocking prerequisites | Yes |
| Automatic drop when marked duplicate | Yes |
| Explicit all-status or deleted-only reads | Yes |

Project open plus closed counts therefore need not sum to all issues; no new someday count is introduced. Existing project and label contracts already enumerate active statuses and do not need changed requirements, but their implementation must stop implicitly including every unfinished status. Dependencies continue using nonclosed semantics, as confirmed in discussion.

### Preserve data through a new migration

Add `0006_someday.sql`, following the rebuild pattern in `0005_doing.sql`. Preserve all columns, IDs, revisions, links, history, relationships, indexes and the AUTOINCREMENT high-water mark, including when the highest allocated ID has been purged or the table is empty. Change only the status constraint. Do not edit old migrations or reinterpret existing open issues as someday.

### Extend existing interfaces

HTTP already accepts status in issue create/update requests. MCP builds status schemas from store definitions; update descriptions and all-status capture instructions, preserving the existing concise instruction limit and revision guards. The default capture of commitments stays open/waiting; possibilities require intentional capture or an explicit request to set work aside.

CLI edit/list already expose status. CLI add currently does not, so add `--status` there to allow creating a possibility in one command. Leave omission empty so the store chooses open or waiting as before; do not let `--wait-on` silently override an explicit incompatible status. No dedicated someday command is required. Existing `reopen` promotes to open and `start` promotes to doing.

### Two fixed views with ordinary GET controls

Add handlers for `/backlog` and `/someday` over the existing service. Both build a fixed view before appending optional filters:

- Backlog: status open, today false, snoozed false, deleted false.
- Someday: status someday, deleted false; its lifecycle guarantees no snooze or pick.
- Common: store priority ordering, 30 results per page, title/notes search and optional project/person IDs.

Use the spec's small URL vocabulary (`q`, `project`, `person`, `page`) rather than accepting arbitrary view JSON. Explicitly parse and validate query values; invalid URL syntax, unknown/repeated parameters and out-of-range values return a safe HTML 400. Translate query-layer field names to the corresponding visible control. Use existing error helpers; do not introduce an error-code family. Valid unknown IDs return no matches and stay visibly selected. Selected deleted contacts/projects can be resolved by ID and labelled without offering all deleted records as ordinary choices.

Load complete nondeleted selector options with `query.EveryMatch`, not the service's default page. Use GET forms for search/selectors; omit page from their submission so changed filters start at page 1. Generate pagination URLs with encoded values, preserving filters. Changing pages does not require JavaScript. A valid page beyond the result count remains empty with a first-page link instead of silently changing the requested page.

### Shared presentation, bounded detail reads

Reuse row rendering across Today and the new pages, adding optional outgoing dependency details for Someday. Fetch full detail only for the current page (at most 30 issues), reusing links, notes and relations. Cache project colour reads within a request as Today does. List data and later details can change between requests/queries; skip missing/deleted or newly ineligible details rather than rendering an item in the wrong view. Do not add an unbounded query to rebuild the entire list in memory. The total is the list query's snapshot; later movement can make a displayed page temporarily shorter until refreshed.

Use direct `blocks` relations for the Someday dependency detail, showing ID and title regardless of the target's current work-list eligibility. Do not traverse indirect dependents or treat sub-issues as dependencies. Existing relation reads omit deleted targets. This communicates consequences without a movement preview or bulk action.

Introduce shared navigation for the three actual work pages. Prototype navigation, filters, paging and the dependency detail in an experiment, then reuse the adopted parts on `/design` and real pages. No mutation controls in this change. Preserve labels, focus visibility and small-screen usability in both themes.

Change the normal page content policy to `form-action 'self'` for GET forms, while keeping scripts forbidden, all assets local and framing forbidden. Update its spec/tests explicitly. Experiments may use same-origin read-only form demonstrations, but design fixtures must not submit mutations or depend on database contents.

## Risks / Trade-offs

- Someday accidentally leaks into current-work lists or counts: audit explicit vs unfinished semantics and extend owning-layer regressions for each distinct query.
- Existing consumers assume five statuses: document the added enum value, update all first-party surfaces, and restart old processes before migration.
- Moving a blocker to someday leaves committed work blocked: this is intentional. Show outgoing dependencies on Someday and retain incoming blocker details in Backlog; bulk movement and confirmation remain future work.
- Keeping due dates/owed-to on possibilities may look contradictory: preserve information and label the status clearly; do not silently erase commitments' context.
- Bounded per-row detail reads are additional queries: accept the existing pattern for a 30-row page; batch only if measured need warrants a separate change.
- Read-only browsing still requires CLI/MCP for promotion: deliberate separation from `add-web-actions`, not a partial implementation of that future change.

## Migration Plan

1. Stop old servers, MCP processes and development runners using the database. Back up the database before any upgraded process opens it.
2. Ship migration, status rules and all first-party interfaces together. Restart processes and MCP sessions with the upgraded binary/schema.
3. Existing issues keep every stored value; only new explicit actions create someday work. Verify the migration on a populated test database and a disposable copy of any real database used for manual verification, never use real data in fixtures or tracked artifacts.
4. Rollback requires stopping writers and restoring the matching pre-upgrade backup; there is no down migration. Startup version checks do not fence already-running old processes.

## Tests

Read docs/testing.md before test changes and docs/errors.md before introducing validation errors. Store tests own lifecycle behavior: extend status/Today/snooze cases for someday, including no-op/stale rejection and ending a doing stretch. Extend view tests for explicit someday, default/deleted selection and full parent reads; extend the existing label/project count cases rather than retesting those SQL rules through the CLI. Extend relation cases for a someday blocker and duplicate. Extend `TestOlderDatabase` through the new migration, including IDs and relationships preserved.

CLI tests own the new add flag and forwarding/presentation for edit/list, including local/remote execution. `TestServicesAgree` owns store/HTTP parity and status round trips, without duplicating lifecycle assertions in route tests. MCP tests own schema exposure and instructions, including capture searches and retained guard requirements.

Web tests over the real store and server own page membership/filter construction, query errors, total/paging links, complete selector options, navigation, row details/escaping, empty states and no writes on GET. Use shared table-driven cases for the two routes where behavior is the same. Existing Today and CSP tests catch regressions in unchanged selection/grouping and the narrowly changed form policy. Extend design-page assertions for new parts. Verify each added or changed regression by breaking the guarded behavior in a temporary copy and confirming failure.

Run `make check` with Go's cache enabled, OpenSpec strict validation, and browser verification of `/design`, the experiment and the real pages in light/dark at desktop and narrow widths, including keyboard navigation. Do not change real tasks to populate a test page.
