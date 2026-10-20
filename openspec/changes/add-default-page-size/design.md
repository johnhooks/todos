## Context

See proposal.md for why, and the specs for the behaviour. Every list, from the command line, the HTTP API or MCP, goes through `query` when the store compiles its view, where `PerPage` 0 today means no limit. `query.View.PerPage` is a plain int, so in Go a view that leaves the page size out holds 0. `todos project show` lists a project's issues with an empty page size, counting on every match.

## Decisions

### One default, where views are compiled

The view compiler sets the page size to 30 when `PerPage` is 0, which in Go is a view that gives none, and the view as applied carries 30. Every list and every entry point gets it from one place, as every other view rule, so the command line against a server pages exactly as it does on a local file.

Alternative: a default per entry point, which would let the command line, the HTTP API and MCP drift apart.

### `-1` is every match, 0 is refused

Every match is asked for with `-1`, so a whole list is always a choice someone made. A page size of 0 means nothing, so where a caller can write one, a JSON view or `--per-page`, it is refused as invalid; the JSON reader tells a `perPage` of 0 from one left out, and the command line a flag set to 0 from one not given. `project show`, which promises every open and waiting issue in a project, asks with `-1`.

## Tests

Following `docs/testing.md`, the default is a `list-query` rule, tested once in the store:

- The Default page size, Every match and Page size of 0 scenarios join the store's and the view reader's tests, and the Large page scenario asks with `-1`; the tests that used `-1` as the invalid page size move to 0 or `-2`.
- `project show` keeps its existing test, with more than 30 issues in the project so it fails if the command takes the default.
- Not tested again in the command line, the HTTP API or MCP, which pass the view through.
