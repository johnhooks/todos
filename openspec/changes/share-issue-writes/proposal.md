## Why

Eight Worker commands make a change to something an issue owns (a label, a link or a comment), and each spells out the same steps: open the transaction, find the issue, refuse it if missing or deleted, touch it, save it, and record one changeset. That is about 25 lines and four constructor arguments repeated in each, 452 lines across the eight. The rules those lines carry, that a deleted issue refuses writes and that a write moves the issue's updated time unless it changed nothing, live in eight copies that can drift. The Go store keeps them in one place, `write` with `liveIssue` and `touchIssue`; the port lost that shape. The MCP server comes next and reads these commands' behaviour through the Workspace, so this is the time to settle it.

## What Changes

- An `IssueWrites` application service in `issue/`: given an issue id, it loads the issue, refuses a missing or deleted one, lets the command make its change, then saves the touched issue and records the command's changes in one transaction. A command that changed nothing writes nothing.
- `AddLabel`, `RemoveLabel`, `AddLink`, `RemoveLink`, `AddComment`, `DeleteComment`, `RestoreComment` and `PurgeComment` run through it, keeping only their own logic and repository.
- No behaviour changes: every result, error, error order, updated time and changeset stays as it is, and tests pin that before the commands move.
- Not included: an `Issue` aggregate owning its links, labels, comments and relations; relations, which touch two issues; the commands that create, update, delete, restore or purge issues, and the project commands, which do not follow this pattern.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a refactor; no requirement changes, so the change sets `skip_specs: true`.

## Impact

- New `worker/src/issue/application/issue-writes.ts`, bound in the issue provider.
- The eight commands and the label, link and comment providers, each command losing its transaction, clock, history and issue repository arguments.
- Tests: new ones for `IssueWrites` and for the refusal order of the eight commands; existing tests unchanged.
- No API, schema, dependency or spec change.
