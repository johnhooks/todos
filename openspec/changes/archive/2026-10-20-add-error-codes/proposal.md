## Why

Every error carries one of four codes, `not_found`, `invalid`, `conflict` or `internal`, so a client cannot tell from the code what went wrong or what to do next. `conflict` covers a stale update, a deleted record, a name or link already taken, a relation loop and a port in use, and the MCP instructions tell agents to read again and retry on any conflict, which helps only the stale update. The same failure also gets different codes by path: a missing project is `invalid` in the store and `not_found` over MCP, a parent loop is `invalid` and a blocking loop `conflict`. The codes are defined in three packages. Every client today is ours or an agent reading the message, so the codes can change now at little cost.

## What Changes

- One list of codes, defined in `internal/errs` and nowhere else; the HTTP API's `forbidden`, `method_not_allowed` and `too_large` and the command line's `usage` move into it.
- **BREAKING**: a code is a general code, or a domain followed by `_` and a kind. The domains are `issue`, `project`, `comment`, `label`, `link` and `relation`. The general codes are `invalid`, `not_found`, `forbidden`, `method_not_allowed`, `too_large`, `usage`, `address_in_use`, `upgrade_needed` and `internal`. A domain takes the kinds `not_found`, `deleted`, `not_deleted`, `exists`, `stale`, `cycle` and `chain`.
- **BREAKING**: `conflict` is gone. A stale update is `issue_stale`; a deleted record is `issue_deleted`, `project_deleted` or `comment_deleted`; restoring or purging a live one is `<domain>_not_deleted`; a name, link or relation already there is `project_exists`, `link_exists` or `relation_exists`; a blocking loop is `relation_cycle`; a duplicate that would chain is `relation_chain`; a port in use is `address_in_use`.
- **BREAKING**: a missing record is `<domain>_not_found`. Bare `not_found` means only a path the server does not have.
- **BREAKING**: a failure decided by the request alone is `invalid`; one decided by what is stored is a domain code, with `field` naming the input that led to the record. So a missing parent or project is `issue_not_found` or `project_not_found` (was `invalid`), a parent loop is `issue_cycle` (was `invalid`), a deleted parent is `issue_deleted` naming `parent_id`, and two links with the same ref in one add are `invalid` (was `conflict`).
- A database newer than this todos is `upgrade_needed`, not `internal`, so the command line prints the message without pointing at the log.
- Any error about one input names it in `field`, not only `invalid`.
- The HTTP status follows the kind: 404 for `not_found`, 409 for `deleted`, `not_deleted`, `exists`, `stale`, `cycle` and `chain`.
- The MCP instructions say to read the issue again and retry on `issue_stale`, not on any conflict.
- `docs/errors.md` explains what the error system is for and its rules; `AGENTS.md` points to it.

## Capabilities

### New Capabilities

- `errors`: the form of a code, the domains, every code and when it is used, and the line between `invalid` and a domain code.

### Modified Capabilities

- `todo-store`: the codes in `Errors`, `Schema upgrades`, `Deleting an issue`, `Restoring an issue`, `Purging an issue`, `Deleted issues`, `Deleting a comment` and `Updating from the version read`.
- `projects`: the codes in `Deleting a project` and `Deleted projects`.
- `issue-relations`: the codes in `Adding a relation`.
- `http-api`: statuses by kind in `Error shape`, and the code in `Patching from the version read`.
- `mcp`: the codes in `Reading an issue`, `Adding an issue` and `Updating an issue`, and the retry rule in `Instructions`.
- `cli`: the code in `JSON output`, and the error in `Naming a project`.
- `logging`: which outcomes log at `info` in `Operations`.

## Impact

- `internal/errs`: a file holding every code, a code type that is also its own match target, the domain list, and a constructor taking a code and a field.
- `internal/store`: about 25 refusals re-coded, including the parent, project and restore checks that turn one code into another.
- `internal/httpapi`: statuses keyed by kind; its own codes move to `errs`.
- `internal/cli`: `usage` and `address_in_use` from `errs`.
- `internal/mcpserver`: the project lookup's codes, the instructions and `update_todo`'s description.
- Tests that assert codes in `errs`, `store`, `httpapi`, `mcpserver` and `cli`.
- `docs/errors.md` (new), `AGENTS.md`, `docs/roadmap.md`.
- The parked Worker keeps its codes. No schema change and no new dependency.
