## Context

`query.Compile` validates a view's fields, operators and values against a `Definition` and builds SQL in which every value is a bound argument. It does not bound the view's size, so SQLite's own limits surface as internal errors: expression depth of 1,000 (a long chain of ANDed filters, or `isAll` with many labels), 32,766 bound variables, and the length of a `LIKE` pattern. The offset `(page-1)*perPage` and the page count `(total+perPage-1)/perPage` are plain `int` arithmetic. After the page is read, `labelsFor` and `blockersFor` bind every listed id into one `IN (...)`, and `History` binds every changeset id on the page the same way. The CLI decodes `--view` with `encoding/json`, which matches keys ignoring case and lets a repeated key overwrite. `decode` turns any string-kinded value into a string first, which includes the `json.Number` that `UseNumber` produces, so a number passes as text. `toID` accepts strings.

## Goals / Non-Goals

**Goals:**
- Every view either runs or is rejected as invalid; none reaches SQLite in a form it refuses.
- One view parser that the CLI and the MCP server share.

**Non-Goals:**
- Limits on stored text, or on the number of records.
- Batching the `IN` lists in delete, restore and purge. A subtree of more than 30,000 issues is not a real case.

## Decisions

**Limits are constants in `internal/query`, checked at the start of `Compile`.** The limits are 100 filters, 500 values per list filter, 5,000 values in all, and 500 characters of search. They are set well inside what SQLite was seen to run: 900 filters, 500 `isAll` labels and 32,000 `isAny` values. 100 filters plus one `isAll` of 500 keeps the expression depth near 600, and 5,000 values plus the search's two arguments stay far under the variable limit. The defaults a definition adds are a handful of filters and are not counted, so a caller's view is judged only by what it sent. Each rejection uses the existing invalid error, with `Field` set to `filters`, `filters[i]` or `search`. Checking in `Compile` puts the limits in front of every list, issues, projects and history alike. Alternative: catch SQLite's errors and translate them. That was rejected: the messages are not a stable interface, and an error after the query has started could not name the key at fault.

**A NUL in the search is rejected in the same check.** SQLite stops reading the pattern at the NUL, leaving `%`. Escaping cannot fix that, and no real search holds a NUL.

**Paging saturates rather than adding a limit.** The spec already says a page past the last returns nothing, so a page whose offset would overflow is treated as past the last: `Compile` checks `page-1 > MaxInt/perPage` and marks the page as skipped, which the store already handles with `Skip` and a separate count. `NewPage` computes `total/perPage` plus one when there is a remainder, which cannot overflow. Alternative: cap `page` and `perPage`. That was rejected because it adds a rule the spec does not need, and any cap would be arbitrary.

**Per-page loaders read in batches of 500 ids.** A small `batches(ids, n)` helper in the store feeds `labelsFor`, `blockersFor` and the history change loader, merging the maps or rows. History repeats its filter arguments per batch, since the change query carries the page's `where`. Each batch is well under the variable limit, even with history's filter arguments. Alternative: select the page again as a subquery instead of binding ids. That was rejected because the second read could disagree with the first if a write landed between them.

**`query.ParseView(data []byte) (View, error)` checks keys exactly.** It walks the JSON with `json.Decoder.Token`. In the view object, each filter object and the sort object, it requires every key to be one of that object's names, exactly, and seen once. Only then does it decode with `UseNumber`. Errors are invalid, with `Field` set to the key's path, such as `filters[0].Field`. The CLI's `parseView` calls it and keeps reporting a bad view as a usage error. If Go 1.27's `encoding/json/v2` is available without an experiment flag, its case-sensitive, duplicate-rejecting decoding replaces the token walk. That is checked first during apply.

**Values keep their JSON type.** In `decode`, a `json.Number` is matched before the named-string conversion. It is accepted only by `ID`, as a whole number. `Text`, `Enum`, `Date` and `DateTime` accept only real strings, and `toID` drops its string case. Go callers already pass `int64` ids and string or named-string text, so the CLI and store callers are unchanged. Apply checks each `query.Is`, `IsAny` and `IsAll` call site for an id passed as a string.

## Risks / Trade-offs

- [A future list needs more than 100 filters or 500 values] → The limits are constants in one place, and raising one only needs a test at the new limit.
- [A string id from a hand-written view now fails] → The spec already says a wrong type is rejected, and the error names the field.
