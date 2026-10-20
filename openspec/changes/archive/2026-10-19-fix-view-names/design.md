## Context

See proposal.md for why, and the specs for the behaviour. A view's JSON names live in `internal/query`: the `json` tag on `View.PerPage`, the `Operator` constants, and the key its page-size errors name. Every entry point reads views through `query.ParseView` and writes them back from `query.View`, so the names change in one package. MCP's description and input schema build their operator lists from `issueFields`, which uses the constants; the instructions' capture rule writes `snoozed isAny` by hand. The command line maps a view error on the page size to its `--per-page` flag in `flagError`.

## Decisions

### Rename, with no aliases

The new names replace the old ones; nothing accepts both. An old key is already refused as an unknown key and an old operator as an unknown operator, so a caller still using them is told, not misread. The callers are the owner, writing views by hand, and agents, which take the names from the description each session.

### Built on `add-default-page-size`

That change rewrites `Paging`, `Page result`, `Listing issues` and `Errors and exit codes` and is not archived yet. This change's deltas for those requirements start from its text, so it must be archived first.

### What stays

Go identifiers (`PerPage`, `OpIsAny`) keep their names; only the JSON changes. The scenario title "Huge perPage" is renamed in the main spec as well as the delta, since OpenSpec matches scenarios by title. The parked Worker keeps DataViews' names.

## Tests

Following `docs/testing.md`, no new behaviour is added, so no new test: every test that writes a view, in `query`, `store`, `cli`, `httpapi` and `mcpserver`, moves to the new names, which proves each entry point reads and writes them. The view reader's existing unknown key test covers an old key refused.
