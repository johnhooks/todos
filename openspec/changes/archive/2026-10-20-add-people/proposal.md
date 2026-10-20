## Why

Who an issue waits on or is owed to is free text, so "Sam" on an issue cannot be matched to the Sam who is a Linear assignee, a GitHub reviewer or a Slack thread's author. A manager's overlay needs to know one person across all three, and a private place for notes on them. This change adds people as records in the store; the changes after it give them commands and MCP tools and make issues point at them.

## What Changes

- A person has a name, unique ignoring case, and optionally an email, a GitHub login, a Linear user id and a Slack member id, each unique among people, so one record names one person in every service. A person has notes, multi-line, for what the owner keeps about them.
- Identities are checked when written: an email holds one `@` with text on each side; a GitHub login is GitHub's form, a leading `@` dropped; a Linear id is a UUID; a Slack id is a member id such as `U0123ABCD`. Email and GitHub login match ignoring case.
- People are created, read, listed through a view, updated, and deleted, restored and purged, as projects are. A deleted person keeps their name and identities, so no one else takes them until they are purged.
- Refusals use a new `person` domain: `person_not_found`, `person_deleted`, `person_not_deleted`, and `person_exists` for a name or identity another person holds, naming the field.
- Every write to a person is recorded in history, readable per person; purging a person erases their history.
- No command, route or tool yet: the store's `People` interface is what `add-people-commands` and `add-people-mcp` build on.

## Capabilities

### New Capabilities

- `people`: person records, their identities and notes, how they are read and listed, and deleting, restoring and purging them.

### Modified Capabilities

- `errors`: the `person` domain and its four codes.
- `history`: person changes are recorded, read by `person_id`, and erased by a purge.
- `todo-store`: `Text values` names a person's single-line and multi-line values.

## Impact

- `internal/store`: a `people` table and a `person_id` column on `changes` in a new migration; `people.go` with the `People` interface; the people view; history for people.
- `internal/errs`: the `person` domain and its codes; `docs/errors.md` lists the domain.
- `docs/roadmap.md`: the people work as four changes.
- `internal/httpapi`: a history change's JSON carries `person_id`, as it carries `project_id`, so the HTTP client reads a person change back whole. No other change to issues, the command line, the HTTP API or MCP; no new dependency.
