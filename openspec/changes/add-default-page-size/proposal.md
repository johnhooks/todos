## Why

A view without `perPage` returns every match. The default list is a few dozen open items, but views over closed or deleted issues, and history, grow with every day the list is used, and one call could flood a terminal, an HTTP answer or an agent's context, whether the agent uses MCP or runs `todos list`.

## What Changes

- `perPage` defaults to 30 for every list, issues, projects and history, from every entry point. `-1` asks for every match; 0, which meant every match, is refused as invalid.
- A paged list already says how many matched and how many pages there are, and the command line already prints "Page 1 of N" when a list does not fit.
- `todos project show` still lists every open and waiting issue in the project.
- `list_todos`'s description and input schema, and `--per-page`'s help, say a page holds 30 by default and `-1` gives every match.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `list-query`: `Paging` defaults `perPage` to 30, with `-1` for every match and 0 refused; `Page result` counts one page for `-1`.
- `cli`: `Listing issues` and `Projects` list a page at a time; `--per-page 0` is the page-size error's example.

## Impact

- `internal/query`: the default page size, applied where a view is compiled.
- `internal/cli`: `project show` asks for every issue with `-1`; `--per-page` help and its error.
- `internal/mcpserver`: `list_todos`'s description and the `perPage` bounds in its input schema.
- `docs/roadmap.md`.
- No schema change and no new dependency.
