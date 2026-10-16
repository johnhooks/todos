## Why

A list returns the view as applied, with its default filters written out, so it can be passed back with `--view` and, soon, by MCP clients. `harden-views` counts every filter in a view against the limit of 100, so a view at the limit comes back holding 102 (`snoozed` and `deleted` added) and is then rejected when passed back. The fuzz test for views found this, and also that a view with an empty key, such as `{"":1}`, was rejected without naming any field, which callers rely on to point at what is wrong.

## What Changes

- The view limits do not count one copy of each filter the list would add by default for that view. A caller's own filters are still limited to 100, and a second copy of a default filter counts like any other.
- An applied view returned by a list always runs when passed back.
- A rejected view with an empty key names `view` as its field, and its message quotes the key as given.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `list-query`: View limits leave out the list's default filters.

## Impact

- `internal/query`: `checkLimits` in `Compile` skips each default filter once; `ParseView` names `view` for an empty key.
- `internal/store/query_fuzz_test.go`: its 100-filter seed passes. The file is new in the same commit series.
- No migration, no new dependencies.
