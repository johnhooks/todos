## Why

Views took WordPress DataViews' names along with its shape: the page size key is `perPage`, and six operators are camelCase (`isNot`, `isAny`, `isNone`, `isAll`, `beforeInc`, `afterInc`). Everything else the store, the command line, the HTTP API and MCP write is snake_case, so a page result carries `per_page` beside a view holding `perPage`. DataViews was an inspiration, not a client; the web pages are htmx, so nothing needs its names.

## What Changes

- **BREAKING**: a view's page size key is `per_page`.
- **BREAKING**: the operators are `is`, `is_not`, `is_any`, `is_none`, `is_all`, `before`, `after`, `before_inc`, `after_inc` and `on`.
- The old names are not accepted: an old key is refused as an unknown key, and an old operator as an unknown operator, both as invalid and naming where they are. The only callers are the owner and agents, which read the names from the tool description and help each session.
- A view error about the page size names `per_page`; the command line still names `--per-page` for its flag.
- Views as applied, in every page result, carry the new names.
- The parked Worker keeps its names; nothing new is built there.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `list-query`: the view's key and operator names in `View shape`, `Operators`, `Enum selections`, `Default filters`, `Paging`, `Page result` and `View limits`.
- `cli`: the names in `Listing issues` and `Errors and exit codes`.
- `history`, `projects`, `todo-store`: the operator names in their reading requirements.
- `http-api`: the names in `Lists take a view`.
- `mcp`: the names in `Listing issues`.

## Impact

- `internal/query`: the JSON names of the page size and the operators, and the key its errors name.
- `internal/cli`: mapping a view error on `per_page` to `--per-page`.
- `internal/mcpserver`: the capture rule in the instructions; the description and schema take the names from `query`.
- Tests across `query`, `store`, `cli`, `httpapi` and `mcpserver` that write views.
- `README.md`, `docs/roadmap.md`, and `list-query`'s purpose, which says the shape was borrowed from DataViews.
- Go identifiers such as `PerPage` and `OpIsAny` are unchanged; no schema change and no new dependency.
