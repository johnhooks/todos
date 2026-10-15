## 1. Query package

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is` and fields with `errs.FieldOf`.

- [x] 1.1 Add `internal/query` with `View`, `Filter`, `Sort`, `Operator`, `Page[T]` and the DataViews JSON tags; verify a view round-trips through JSON with the exact keys `search`, `filters`, `field`, `operator`, `value`, `sort`, `direction`, `page` and `perPage`
- [x] 1.2 Add the value decoders (enum, id, bool, date, date or time, string) accepting both JSON and Go forms; verify whole floats and digit strings decode as ids, and fractions, zero, unknown enum members, empty lists and a time given to `on` are rejected
- [x] 1.3 Add `Definition` and `Compile`: field lookup, operator check, defaults, sort with nulls last and id tiebreak, page and per page; verify on a test definition the Unknown field, Operator not allowed, Value not allowed, Unsortable field, Empty list value, Replacing a default and Defaults shown scenarios, the `filters[i]` field in each error, and that no filter value appears in the SQL text

## 2. Store

- [x] 2.1 Define the issue fields, defaults and sorts, and change `ListIssues` to take a view and return `Page[Issue]`, counting with `COUNT(*) OVER ()` in the page query; move `GetIssue` and every store test off `IssueFilter` and delete it; verify the existing Reading issues scenarios still pass under their new filters
- [x] 2.2 Cover the new issue filters and sorts; verify the Top level only, No priority, Labels, Snoozed included, Deleted issues, Due on or before, Closed today, Due date descending and Recently changed scenarios, and `project_id is null`
- [x] 2.3 Cover paging; verify the Second page and Past the end scenarios, `perPage` 0 returning everything with 1 page (0 when nothing matches), negative `perPage` and page rejected and page 0 read as the first page, and that consecutive pages of a sorted list with tied values neither repeat nor skip an issue
- [x] 2.4 Change `History` to take a view and page by changeset; delete `HistoryFilter`; verify the One timeline, Only the asked-for record, Since a time, Latest first one page and Search rejected scenarios, and not-found for a missing issue
- [x] 2.5 Update the list and history entries in the no-content log test; verify a list with a search and a person filter logs neither value

## 3. Command line

- [x] 3.1 Build the view from `list`'s flags, with `--all` including snoozed; verify the Default list, Waiting on a person, Done today, Everything live and Empty list scenarios
- [x] 3.2 Add `--sort`, `--desc`, `--page` and `--per-page`, the page line in text and the page object in JSON; verify the One page and Recently closed first scenarios and the JSON keys
- [x] 3.3 Add `--view`, inline or `-` for standard input, rejecting unknown keys and any filter, sort or page flag beside it; verify the View from standard input, View with flags and Bad view scenarios, and malformed JSON exiting 2

## 4. Wrap up

- [x] 4.1 Replace `IssueFilter.Blocked` in `openspec/changes/add-issue-relations` (design, spec and task 2.4) with a `blocked` field taking `is` true or false, and run `openspec validate add-issue-relations --strict`
- [x] 4.2 Add the `add-list-query` row to phase 2 of `docs/roadmap.md` after `add-cli-issues`, add full-text search to Later, and describe `--sort`, `--page`, `--per-page` and `--view` in the README's usage
- [x] 4.3 Run `go vet ./...` and `go test -race ./...`; verify both pass
