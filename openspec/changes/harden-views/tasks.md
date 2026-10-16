## 1. Query

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [ ] 1.1 Add the view limits and the NUL check to the start of `Compile`, each naming its key; verify the Too many filters, Too many values, Search too long and NUL in a search scenarios in `query_test.go`, plus a view over the 5,000 total
- [ ] 1.2 Make the offset and page count overflow-safe; verify the Page too far to count and Huge perPage scenarios, and that a page of `MaxInt` with `perPage` 1 is skipped
- [ ] 1.3 Make `decode` keep JSON types: `json.Number` only for ids, strings only for text, enum and date kinds, and no string ids; verify the Number for a text field and String for an id field scenarios, and check every Go call site of `query.Is`, `IsAny` and `IsAll` passes ids as integers
- [ ] 1.4 Add `query.ParseView`: first check whether `encoding/json/v2` is usable on Go 1.27 without an experiment flag, otherwise walk tokens to check keys exactly and once; verify the Key in another case and Repeated key scenarios, unknown keys in a filter and in the sort, and that a valid view round-trips

## 2. Store

- [ ] 2.1 Add a `batches` helper and use it in `labelsFor`, `blockersFor` and the history change loader; verify the Large page scenario with 40,000 issues inserted in one transaction, and a history page of more than 32,766 changesets
- [ ] 2.2 Verify the At the limits scenario runs against SQLite for the issue view, and that the same view one past each limit is rejected as invalid rather than internal
- [ ] 2.3 Remove the paging-overflow skip from `internal/store/query_fuzz_test.go`; verify the saved corpus passes and `go test ./internal/store -run '^$' -fuzz '^FuzzViews$' -fuzztime 60s` finds nothing

## 3. Command line

- [ ] 3.1 Make `parseView` call `query.ParseView`, keeping a bad view a usage error that names the key; verify `todos list --view '{"PERPAGE":1}'` exits 2 naming `PERPAGE` and the existing view tests pass

## 4. Wrap up

- [ ] 4.1 Run `make check`; verify it passes
