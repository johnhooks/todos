## Why

The MCP server will take views from agents, so a view is about to become untrusted input. Today a view the store cannot run fails as an internal error rather than being rejected, paging arithmetic can overflow, a long list cannot be loaded at all, and the view's JSON is read more loosely than the spec says. Each needs fixing before `add-mcp-server` passes views through.

## What Changes

- A view has explicit limits: at most 100 filters, at most 500 values in one list filter, at most 5,000 values across all filters, and a search of at most 500 characters. A view over a limit is rejected as invalid, naming the key at fault, instead of failing inside SQLite with "Something went wrong".
- Paging cannot overflow. A page whose offset lies beyond any count is past the last page and returns no items with the right total, and the number of pages is computed without overflow, so it is 1 or more whenever anything matched.
- Labels, blockers and history changes for a page are loaded in batches, so a page of any size works, including `todos list` with every match on one page.
- View JSON keys must match exactly: `perPage`, not `PERPAGE`. A key given twice is rejected rather than the last one winning.
- A filter value of the wrong JSON type is rejected: a number where text is expected, and a string where an id is expected.
- A search holding a NUL character is rejected, rather than matching every record.

Not in this change: limits on the size of stored text, and Unicode case folding in search.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `list-query`: the view shape is read strictly, filter values must have the right JSON type, views have size limits, and paging holds for any page and `perPage`.

## Impact

- `internal/query`: limits checked in `Compile`, overflow-safe offset and page count, stricter value decoding, and a view parser that checks keys exactly.
- `internal/store`: `labelsFor`, `blockersFor` and the history change loader read in batches. The NUL check sits with the search.
- `internal/cli`: `parseView` uses the query package's parser.
- `internal/store/query_fuzz_test.go`: the skip for paging overflow goes.
- No migration and no new dependencies.
