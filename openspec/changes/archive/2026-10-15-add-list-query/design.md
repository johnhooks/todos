## Context

`ListIssues(ctx, IssueFilter)` in `internal/store/read.go` builds a WHERE clause from thirteen struct fields, applies one fixed `ORDER BY` and returns every row. `History(ctx, HistoryFilter)` does the same for changes. Both are called from the CLI's `list`, from `GetIssue` (sub-issues), and from about fifty places in the store tests. The view shape comes from WordPress DataViews (`filters[].field/operator/value`, `sort`, `page` and `perPage`). See proposal.md for why.

## Goals / Non-Goals

**Goals:**
- One query language for every entry point. The CLI builds a view from flags, MCP takes it as JSON, the web list builds it from its controls; all get the same validation, errors and results.
- One view type that the store, the CLI's `--view`, and later MCP and the web list all pass unchanged.
- No caller-supplied string ever reaches SQL except as a bound argument.
- Adding a field (`blocked` next) is one entry in a table, not a new struct field and a new branch.

**Non-Goals:**
- Full-text search; `search` keeps today's `LIKE` match and a later change can swap the matcher behind it.
- Views for projects, labels or comments.
- Views for reads that are not a flat page of rows: grouped, ranked or aggregated reads, or an OR across fields. Those are store methods with their own SQL; they may compile a view to reuse its filters (`Compiled.Where` and `Args`) and add their own grouping. The view is data, so nothing ties the SQL behind it to one shape.
- Matching every DataViews operator; only those the fields need (`isNotAll`, `notOn`, `between`, `inThePast` and `over` are left out until something asks for them).

## Decisions

**A small `internal/query` package holds the shape and the compiler.** It has `View`, `Filter`, `Sort`, `Operator` and `Page[T]` (items, total, page, per page, pages, applied view), and a `Definition` per list: its fields, sorts, defaults and default sort. `Compile(v View, d Definition)` returns the WHERE fragment, its arguments, the ORDER BY, the limit and offset, and the applied view, or an `*errs.Error`. The store owns the issue and history definitions, since they hold SQL. Keeping the compiler out of the store keeps it testable on its own and lets a later projects view reuse it. JSON tags match DataViews: `search`, `filters`, `field`, `operator`, `value`, `sort`, `direction`, `page`, `perPage`.

**Fields are functions, not column names.** A common shortcut maps a field to a column and falls back to the raw field name when there is no mapping, so an unknown field becomes SQL. Here a field definition holds its accepted operators, its value kind, and a function from (operator, decoded value) to a clause and arguments. Lookup misses are errors. This also covers the fields that are not columns: `person` is an `OR` over two columns, `labels` and `link` are `EXISTS` subqueries, `snoozed` compares against today, `parent_id is null` is `IS NULL`.

**Values are decoded per kind before any SQL is built.** A filter's `value` is `any`: JSON gives `string`, `float64`, `bool`, `nil` and `[]any`, while Go callers pass `int64`, `[]string` and the like. Each kind (enum of strings, id, bool, date, date or time, free string) has one decoder that accepts both forms, rejects fractions and non-positive ids, and checks enum members. The operator decides whether a single value, a list or null is expected. Errors use `errs.Field` with the field set to `filters[i]` (zero-based), `sort`, `page` or `perPage`, and a message naming the field and operator, so the CLI and MCP can point at the bad part.

**Dates against stored times use the store's clock.** Timestamps are stored as UTC text. A date given for `created_at`, `updated_at`, `closed_at` or `at` becomes the start and end of that day in the location of the store's clock (`s.now()`), converted to UTC text, so `on 2026-10-15` is `>= start AND < next start`. A full RFC 3339 time is used as given. `due_on` is a date column and compares as text. `on` with a time is rejected, as a day is meant.

**Defaults are filters the definition adds when the field is absent.** The issue definition has defaults for `status`, `snoozed` and `deleted`, with one rule in code: when the view has `deleted is true`, the status and snoozed defaults are skipped, matching today's behaviour for deleted listings. The applied view returned carries them, so `--json` shows exactly what was asked.

**Sorts are named ORDER BY lists, nulls last, id last.** Each sortable field maps to its ordering. Every sort puts empty values last (`x IS NULL, x DIR`) whatever the direction and ends with `i.id DIR`, so pages never overlap or skip on unchanged data. `priority` keeps its current secondaries: undated last, then due date, then created time, ascending whatever the direction.

**Page numbers, with the count in the page query.** Offsets are simple for every caller and match DataViews; a cursor would protect against a row moving between pages, which at this scale is accepted. The page query selects `COUNT(*) OVER ()`, which is computed before LIMIT, so the total and the items come from one statement and always agree; a separate count runs only for a page past the end, which has no rows to carry it. This replaces a count in a read transaction, which would take the write lock, since the store opens transactions with `_txlock=immediate`. `perPage` 0 means no LIMIT. Page 0 is the first page, as Go cannot tell it from an omitted page. Labels are still filled by one query over the page's ids.

**History pages by changeset.** The view first selects matching changeset ids (`DISTINCT`, ordered by `at` then id, limited), counts them with the same WHERE, then loads the matching changes for those ids. Today's grouping of adjacent rows into changesets is kept.

**Internal callers build views in Go.** `GetIssue`'s sub-issue list becomes a view with `parent_id`, every status, both snoozed values and the issue's deleted state. Small helpers (`query.Is`, `query.IsAny`) keep those and the tests short. `IssueFilter` and `HistoryFilter` are removed rather than kept as wrappers, so there is one way to list.

**The CLI builds a view from flags, or takes one whole.** Each existing flag appends a filter: `--due` is `due_on beforeInc`, `--closed-since` is `closed_at afterInc` with the date, `--top` is `parent_id is null`, `--snoozed` is `snoozed isAny [true,false]`, `--project` resolves a name to an id first. `--all` sets `status` to all four and `snoozed` to both. `--view` decodes JSON strictly (unknown keys rejected); malformed JSON or mixing it with filter, sort or page flags is a usage error (exit 2), while a well-formed view the store rejects is a store error (exit 1). In `--view`, `project_id` takes ids only; names are a CLI flag convenience.

**Output.** JSON becomes `{"items": [...], "total", "page", "per_page", "total_pages", "view"}`: the page fields are snake_case like all other CLI output, and `view` keeps DataViews keys so it can be fed back to `--view`. Text prints the same table and, when the page holds fewer issues than matched, a last line `Page 2 of 3, 45 issues.`

**Field names follow the issue JSON.** `due_on`, `project_id`, `parent_id`, `labels`, `created_at` and so on are the keys a client already sees in an issue, so it filters by what it reads. `person`, `link`, `snoozed` and `deleted` are derived and named for what they test.

## Risks / Trade-offs

- [A row moves between page reads and is shown twice or skipped] → Accepted for a single-user list; ids break ties so unchanged data pages cleanly.
- [JSON numbers arrive as `float64`] → The id decoder accepts whole floats and digit strings and rejects anything else.
- [DataViews renames or adds operators] → Names are copied from its constants today; the compiler rejects unknown ones, so drift shows as an error, not a silent full list.
- [CLI JSON for `list` changes from an array to an object] → `add-cli-issues` is not released; nothing reads it yet.
- [About fifty store test call sites change] → Mechanical; the helpers keep each one a line.
- [`add-issue-relations` written against `IssueFilter.Blocked`] → Its artifacts are updated to a `blocked` field before it is applied.

## Migration Plan

No data change. Applied after `add-cli-issues` and before `add-issue-relations`.
