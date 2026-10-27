## 1. Persist and validate Someday

- [ ] 1.1 Add the next migration `0006_someday.sql` preserving the complete issue table, indexes, references and AUTOINCREMENT sequence. Extend `TestOlderDatabase` to verify every existing value/revision/history relationship survives, including doing issues and IDs above the highest remaining row, plus the empty-table sequence case.
- [ ] 1.2 Add the someday enum and implement the Someday lifecycle through existing store writes. Extend `TestStatusRules`, `TestPickingForToday` and `TestTimeDoing` for set-aside clearing, conflicting explicit inputs, promotion, reopening, ending doing and no cascading status change; reuse existing revision/no-op tests where sufficient, adding a someday case only for a distinct uncovered regression.
- [ ] 1.3 Separate default/current-work statuses from all unfinished statuses in views and count queries. Extend existing store view, parent-read, project-count and `TestListLabelsCounts` cases to prove someday is explicitly queryable and included in full child/deleted/all-status reads but excluded from default lists, active counts and closed counts.
- [ ] 1.4 Preserve someday as an active dependency and as an unfinished duplicate candidate. Extend the existing relation scenarios for Someday blocker and Marking a someday duplicate, proving dependent statuses/picks do not move.

## 2. Expose the status consistently

- [ ] 2.1 Add CLI creation `--status`, update edit/list help and retain explicit all-status coverage. Verify Capture a possibility, Set aside from the command line and Find possibilities through existing CLI test surfaces, including unchanged default/wait-on behavior; do not repeat store transition rules.
- [ ] 2.2 Update MCP schemas, status descriptions and initialization/capture instructions for someday while preserving revision guards and instruction-size limits. Extend existing MCP schema/instruction tests for Someday in duplicate searches and advertised status values; verify existing invalid-input and precondition cases still pass.
- [ ] 2.3 Verify HTTP create/read/update/list preserve the new enum and expected revisions by extending `TestServicesAgree` for Someday through the HTTP client. Reuse existing JSON/HTTP validation tests instead of duplicating lifecycle tests at the route layer.

## 3. Read-only web lists

- [ ] 3.1 Prototype shared work-list navigation, filters, paging and outgoing dependency details in a design experiment using made-up data. Verify the experiment in light/dark at desktop and narrow widths with keyboard focus before adopting the new parts, following docs/design-system.md.
- [ ] 3.2 Add the shared URL-to-view adapter and `/backlog` and `/someday` handlers over the existing service. Verify Backlog membership, Someday membership, Combined filters, Invalid filter, Paging keeps the selection and Missing selection and empty page with real-store/server web tests. Cover no writes on GET and preserve fixed page constraints regardless of input.
- [ ] 3.3 Load complete project/person selector options and resolve selected deleted or missing IDs without losing the filter. Verify Selector options beyond the default page plus selected deleted/missing entity behavior through the web surface, without exposing private person notes.
- [ ] 3.4 Adopt the shared navigation, controls, list panels and row details; render direct live blocks targets on Someday without traversing or moving dependents. Verify Navigate the lists, Possibilities with consequences, Blocked work remains in Backlog, empty states and safe stored-text rendering. Reuse existing Today tests to protect its unpaged selection and Doing/Next grouping.
- [ ] 3.5 Permit only same-origin form submissions in the page content policy while retaining no scripts, local assets and framing protection. Extend the existing policy and method tests for safe GET filters and rejected mutation methods; integrate the adopted components into `/design` and verify Work-list design examples without database access.

## 4. Documentation and verification

- [ ] 4.1 Update README, docs/roadmap.md, docs/design-system.md and docs/term-sheet.md for the implemented status, list membership, navigation and CLI usage, keeping future browser actions and scheduling separate. Verify documentation matches the delta contracts, includes upgrade/restart guidance and contains no real task data.
- [ ] 4.2 For each added or materially changed regression, break its guarded behavior on a temporary copy and confirm failure; fix or remove assertions that cannot catch a unique regression. Record the evidence locally under tmp/, not in tracked test fixtures.
- [ ] 4.3 Run `make check` with Go's test cache enabled, strict change validation and main-spec validation. Browser-check the experiment, `/design`, Today, Backlog and Someday in light/dark at desktop/narrow widths, including search, filters, pagination, focus, long text and empty states; verify all controls are read-only and preserve useful navigation.
