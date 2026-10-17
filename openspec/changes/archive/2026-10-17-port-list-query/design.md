## Context

See proposal.md for why. The Go view lives in `internal/query` (parse, decode, compile, about 700 lines) with one `Definition` per list in `internal/store/views.go` and `history.go`. A Go `Definition` mixes the rules of a list (fields, operators, value kinds, defaults) with its SQL (columns, clauses, sort expressions). The Worker's layers keep SQL out of the domain, and its lists today go through `ListIssues`, `ListProjects` and `GetIssueHistory` with stand-in inputs and hand-built SQL in the readers.

Three platform facts shape the port:
- `JSON.parse` keeps the last of two repeated keys and cannot report where a key was, while the Go version rejects both through `encoding/json/v2`.
- JavaScript numbers hold whole numbers exactly only up to 2^53, while the spec's paging scenarios use 2^63 - 1.
- The Worker has no local time zone, and the specs measure dates in local days.

## Goals / Non-Goals

**Goals:**
- Every `list-query` scenario, and the issue, project and history listing scenarios of `todo-store`, `projects` and `history`, hold in the Worker, apart from the differences the `worker` delta names.
- The rules of a view are pure and tested without storage; SQL is only in infrastructure.

**Non-Goals:**
- The `link` and `blocked` issue fields, which need links and relations ported first.
- Folding letters outside ASCII.
- A web page or MCP tool over the views; they come with their own changes.

## Decisions

### A `query` package, split at the SQL line
`src/query/` holds:
- `types.ts`: `View`, `Filter`, `Sort`, `Operator`, `Direction`, the field kinds, `ListSpec` (a list's fields, sorts, default sort, defaults and whether it can be searched) and `AppliedView` (the view checked, defaults added, values decoded, paging worked out).
- `domain/parse-view.ts`: `parseView(value: unknown): View`, checking the shape of an already-parsed value: exact keys, each part's type, nothing ignored.
- `domain/apply-view.ts`: `applyView(view, spec, zone): AppliedView`, doing in order what `Compile` does before SQL: the limits (with one copy of each default left out of the counts), the search checks, defaults for fields the view leaves out, each filter's field, operator and value, the sort, and paging. Errors name the key as the Go version does (`filters[0]`, `sort`, `search`, `page`, `perPage`).
- `domain/decode.ts`: value kinds `enum`, `id`, `bool`, `date`, `datetime` and `text`, by JSON type, so a number never passes as text and a string never passes as an id.
- `infrastructure/compile-sql.ts`: turns an `AppliedView` and a list's SQL table (per field a column or a clause builder, per sort an expression, an empty test and fixed tiebreaks) into `where`, its one bound JSON argument, `orderBy`, `limit`, `offset` and whether the page lies past every match. Values only ever reach SQL as bound arguments.
- `infrastructure/strict-json.ts`: the strict JSON reader below.

Alternative: one `Definition` holding both, as in Go. It would put SQL into the domain, or move the view's rules into infrastructure where they can only be tested against storage.

### Lists defined per feature, in two halves
Each list is defined by its feature: `issue/domain/issue-list.ts` gives the `ListSpec` (fields with kinds, allowed values and operators, sortable fields, the default sort, the defaults and the `deleted is true` exception), and `issue/infrastructure/issue-list-sql.ts` gives its SQL table. The same goes for `project` and `history`. The fields, operators and defaults are those of `internal/store/views.go` and `historyView`, less `link` and `blocked`. The application queries `ListIssues`, `ListProjects` and `ListHistory` take a `View`, apply it with their feature's spec and hand the `AppliedView` to the reader. `ListHistory` replaces `GetIssueHistory`, checking that a named issue or project exists, as `History` does in Go.

### Tokens in their own file
`ListHistory` needs the issue and project repositories, so the history provider would import the issue and project providers, which already import it: a circular import. Each feature's container tokens move from `provider.ts` to `tokens.ts`, which imports nothing at runtime but `Token`, and providers import each other's tokens instead of each other.

### A strict JSON reader for text the Worker reads
`readJson(text)` is a small recursive-descent parser that builds the same values as `JSON.parse`, but rejects a repeated key in an object and reports where a failure is as a key path (`filters[0].value`) or a byte offset. It is used wherever the Worker reads JSON text itself: the `view` query parameter now, request bodies later. A view that arrives as an object (over RPC, or later as MCP tool arguments parsed by the SDK) goes straight to `parseView`, which still rejects a key in another case and a wrong type but cannot see a repeated key. Alternatives: `JSON.parse` with a reviver, which never sees the repeat; a package for it, which adds a dependency for about 150 lines that the Go `TestParseView` cases and fuzz seeds can pin down.

### Whole numbers beyond 2^53
`page` and `perPage` take any non-negative whole JSON number (`Number.isInteger`), even one too large to be exact. If `(page - 1) * perPage` is beyond `Number.MAX_SAFE_INTEGER`, the page lies past every match and only the total is counted, as `beyond` does in Go. A `perPage` beyond it is bound as no limit, since no list holds that many records. An id is any whole number above 0; one beyond 2^53 is bound as a number and matches nothing. The spec's `9223372036854775807` scenarios then hold, although the number itself is rounded.

### Search length in characters
The 500-character search limit counts code points (`[...text].length`), as Go counts runes, so an emoji counts as one character rather than as two UTF-16 units.

### The time zone
`TIME_ZONE` is a `vars` entry in `wrangler.jsonc` and so a typed `Env` field. The Workspace binds it in the container as a `Zone`, `shared/domain/zone.ts`, built once with `Intl.DateTimeFormat`, which throws on an unknown name. That error is kept, like a schema error, and fails every request with an internal error, so a mistyped zone cannot shift days unnoticed. A `Zone` gives:
- `startOfDay(date)`: the UTC timestamp at which a `YYYY-MM-DD` day starts in the zone. It is computed from the zone's offset at that instant, checked a second time across a daylight-saving change.
- `today(now)`: the zone's date at a timestamp.

`applyView` turns a `datetime` filter given as a date into the day's start and the next day's start. The issue list's `snoozed` field and its default compare with `zone.today(clock.now())`. With no setting the zone is UTC, and the arithmetic is the identity.

### Fitting Durable Object SQLite's limits
Durable Object SQLite allows at most 100 bound parameters in a query, `LIKE` patterns of at most 50 bytes, and expressions at most 100 deep; each was probed in workerd. The spec's limits (100 filters, 500 values in one, 5,000 in all, a 500-character search) are kept, so the compiler differs from Go's:
- All of a query's values are bound as one JSON array, `?1`, and each is read with `json_extract(?1, '$[n]')`; a list operator reads its whole list as `IN (SELECT value FROM json_each(?1, '$[n]'))`. A query then uses one parameter however many values it holds, and values still never appear in the SQL text.
- Search is `instr(lower(column), lower(text)) > 0`, which has no pattern length limit and needs no escaping.
- Conditions are joined into a balanced tree of `AND`s, so 100 filters and their defaults nest about seven deep rather than a hundred.
- `labels isAll` counts the issue's labels among the given names and compares the count with the number of distinct names given, one expression rather than one `EXISTS` per name, which also keeps the statement short.

Alternative: the Go shape with smaller Worker limits (about 40 filters, 90 values, a 20-character search), recorded as a difference in the spec. Rejected so the view a list accepts is the same in both apps.

### Matching ignoring case
SQLite's `lower()` folds ASCII letters only, so search compares `lower()` of both sides. `person` compares `waiting_on` and `owed_to` with `COLLATE NOCASE`. `labels` compares `labels.name`, which is `NOCASE` by its column, and keeps that collation through `IN (SELECT ... json_each ...)`. The `title` sort is `i.title COLLATE NOCASE` and the `name` sort is `p.name`.

### The page result and the API
`Page<T>` in `shared/types.ts` gains `view`, the applied view, which can be passed back as given. The Workspace's RPC methods `listIssues(view)`, `listProjects(view)` and `listHistory(view)` take `unknown` and parse it inside the object. The HTTP routes `GET /api/issues`, `GET /api/projects` and `GET /api/history` read `?view=` with `readJson` and pass the value on. `GET /api/issues/:id/history` stays as a shortcut for the view `issue_id is :id` and returns that page. The stand-in query parameters and RPC inputs are removed; nothing outside this repo uses them yet.

## Risks / Trade-offs

- [The strict reader parses differently from `JSON.parse`] → Its tests compare its output with `JSON.parse` on every valid case, and port Go's `TestParseView` cases and the view fuzz seeds.
- [`Intl` time zone support or daylight-saving arithmetic is wrong in workerd] → The zone's tests run in workerd, at both 2026 daylight-saving changes for `America/Chicago` and at a zone east of UTC.
- [Large pages are slow on Durable Object storage] → The 40,000-issue scenario runs as a test, so a slow page shows up in `make check`.
- [A view arriving as an object cannot reject a repeated key] → Accepted and stated in the `worker` delta; it applies to RPC now and to MCP tool arguments later, which the SDK has already parsed.
- [Two places define a list] → Each feature's spec and SQL table sit side by side; a test checks that every field and sort in a spec has an SQL entry.

## Migration Plan

No schema change and no stored data affected. The Worker's API changes before anyone depends on it. `add-worker-scaffold` is archived before this change, since this change adds requirements to the `worker` capability it creates.

## Open Questions

- Whether a property-based test of views, as `FuzzViews` is in Go, is worth a `fast-check` dependency. The seed table covers the known cases for now.
