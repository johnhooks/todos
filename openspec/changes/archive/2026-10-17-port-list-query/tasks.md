## 1. Strict JSON and the view

- [x] 1.1 Write `query/infrastructure/strict-json.ts`, `readJson(text)`, rejecting a repeated key and naming key paths or byte offsets; verify it matches `JSON.parse` on valid input and rejects `{"perPage":2,"perPage":3}` naming `perPage`, with Go's `TestParseView` cases ported
- [x] 1.2 Write `query/types.ts` and `query/domain/parse-view.ts`; verify the View shape, Key in another case and empty view scenarios, wrong types per key, and that nothing in a view is ignored
- [x] 1.3 Write `query/domain/decode.ts` for the value kinds by JSON type; verify Go's `TestDecode` cases, including Number for a text field and String for an id field

## 2. Time zone

- [x] 2.1 Write `shared/domain/zone.ts` with `startOfDay` and `today`; verify UTC, `America/Chicago` on both 2026 daylight-saving changes, a zone east of UTC, and that an unknown name throws
- [x] 2.2 Add `TIME_ZONE` to `wrangler.jsonc` `vars`, regenerate types, bind the zone in the container, and keep an unknown zone as an error failing every request; verify the Unknown zone and No setting scenarios

## 3. Applying and compiling

- [x] 3.1 Write `query/domain/apply-view.ts`: limits with defaults left out once, search checks, defaults, filters, sort and paging, including numbers beyond 2^53; verify Go's `TestCompileErrors`, `TestAtTheLimits`, `TestDefaultsOutsideTheLimits`, `TestDefaultsShown`, `TestNewPage` and `TestSkip` cases, and the limit seeds from `FuzzViews`
- [x] 3.2 Write `query/infrastructure/compile-sql.ts`; verify Go's `TestCompile` cases and that no filter value appears in the SQL text (`TestNoValueInSQL`)

## 4. Lists

- [x] 4.1 Define the issue list (`issue/domain/issue-list.ts`, `issue/infrastructure/issue-list-sql.ts`) without `link` and `blocked`, replace `IssueListQuery` and the reader's hand-built SQL, and make `ListIssues` take a view with today from the zone; verify against SQLite the `list-query` scenarios and Go's `TestIssueViewFilters`, `TestIssueViewSnoozedAndDeleted`, `TestIssueViewSorts`, `TestIssuePaging`, `TestIssueViewLimits`, `TestPageTooFarToCount` and `TestAppliedViewAtTheLimitsPassedBack` cases, the Link filter and the case scenarios
- [x] 4.2 Define the project list and make `ListProjects` take a view; verify the `projects` listing scenarios, the `deleted is true` exception and sorting by `name` ignoring ASCII case
- [x] 4.3 Define the history list and replace `GetIssueHistory` with `ListHistory`, checking that a named issue or project exists; verify the `history` reading scenarios, including paging that counts changesets and a deleted issue's history
- [x] 4.4 Check that every field and sort in each list's spec has an SQL entry; verify with a test over the three lists
- [x] 4.5 Run the 40,000-issue Large page scenario; verify every issue comes back with its labels

## 5. Workspace and HTTP

- [x] 5.1 Add `view` to `Page`, change the Workspace's `listIssues`, `listProjects` and `listHistory` to take a view object, and remove the stand-in inputs; verify the Key in another case over RPC and Defaults shown scenarios through the object
- [x] 5.2 Read `?view=` with `readJson` on `GET /api/issues`, `/api/projects` and `/api/history`, and keep `/api/issues/:id/history` as a shortcut returning a page; verify the Two filters over HTTP, Repeated key over HTTP, Page too far to count, Closed on a day in the zone and Snooze ends on the zone's date scenarios end to end

## 6. Wrap up

- [x] 6.1 Update `README.md` for `TIME_ZONE` and the `view` parameter, and add `port-list-query` to `docs/roadmap.md`; verify both read correctly
- [x] 6.2 Run `make check` and `pnpm coverage`; verify both pass and the `query` package's branches are covered apart from defensive ones
