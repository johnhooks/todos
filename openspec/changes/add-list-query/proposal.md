## Why

Every list returns every matching row in one fixed order, and history returns every changeset ever recorded. That is fine for a terminal with a hundred issues, but the next layers need more: the MCP server must hand a Claude session a bounded page, and the web list needs sorting ("Done today" by closed time, "recently changed" by updated time) and paging. Filtering is already broad, but it is a struct of special-purpose fields that every new filter (`blocked` from `add-issue-relations` is next) has to widen.

## What Changes

- Listing issues and reading history take a **view**, in the shape of WordPress DataViews: `search`, `filters` (each a `field`, an `operator` and a `value`), `sort` (`field` and `direction`), `page` and `perPage`. It replaces `IssueFilter` and `HistoryFilter`. **BREAKING** for store callers; there are none outside this repository.
- Every filterable and sortable field has a fixed name, a fixed set of operators and a typed value. An unknown field, an operator the field does not support, or a value of the wrong type is rejected as invalid, naming the filter. Nothing is ignored.
- Issue fields: `status`, `priority`, `project_id`, `parent_id`, `label`, `person`, `link`, `due_on`, `created_at`, `updated_at`, `closed_at`, `snoozed` and `deleted`. Every filter the store has today is expressible, and a few become possible for the first time: no priority, no project, a priority or status excluded, a label among several, due after a date.
- The current defaults become default filters that apply only when the view has no filter on that field: `status` open or waiting, `snoozed` false, `deleted` false. The result returns the view with its defaults filled in, so a caller sees what it got.
- Sorting by `priority` (the current order, and the default), `due_on`, `created_at`, `updated_at`, `closed_at`, `title` or `id`, ascending or descending; empty values sort last either way and ties break by id.
- Paging by page number. A list returns its items with the total that matched and the page count. `perPage` 0 returns every match, which the CLI keeps as its default.
- History is read through a view with fields `issue_id`, `project_id` and `at`, sorted by `at`, paged by changeset.
- `todos list` keeps its flags, which now build filters, and gains `--sort`, `--desc`, `--page`, `--per-page` and `--view`, which takes a whole view as JSON. `--all` now also includes snoozed issues. JSON output becomes an object holding the items, the total and the page. Text output ends with the page and total when only part of the list is shown.
- Search keeps today's behaviour, a case-insensitive match on title and notes, under the view's `search`. Better search (word matching, ranking) is a separate change.

Not in this change: full-text search; filters by who an issue waits on or is owed to separately (`person` still matches either); views for projects, labels or comments, which stay short; saved views; a `todos history` command.

## Capabilities

### New Capabilities
- `list-query`: the view shape, the operators, how a view is validated, defaults, sorting, paging and the result returned.

### Modified Capabilities
- `todo-store`: Reading issues lists through a view, with the issue fields, defaults and sorts replacing the fixed filter list and order.
- `history`: Reading history takes a view with paging and a sort direction.
- `cli`: Listing issues gains sorting, paging and `--view`, `--all` includes snoozed issues, and the JSON output becomes a page object. This modifies the requirement added by `add-cli-issues`, so it applies after that change is archived.

## Impact

- `internal/query` (new): view types, operators, and the code that turns a view into SQL from a table of fields.
- `internal/store`: `ListIssues` and `History` take a view and return a page; the issue and history field tables; `GetIssue` and other internal callers move off `IssueFilter`. No migration.
- `internal/cli`: `list` builds a view; new flags; page output in text and JSON.
- `openspec/changes/add-issue-relations`: its `IssueFilter.Blocked` becomes a `blocked` field; its artifacts need that edit before it is applied.
- `docs/roadmap.md`: new phase 2 row before `add-cli-links`; full-text search added to Later.
- Depends on `add-cli-issues`. No new dependencies.
