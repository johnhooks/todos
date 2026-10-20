## Why

People can be managed from the command line and the HTTP API, but agents cannot reach them, and agents are how the people get in: a session reads the team roster and the services' user lists, and fills in each person's email, GitHub login, Linear id and Slack id. It also keeps them current as it meets someone in a ticket or a thread, and reads and adds to the notes the owner shares about them. This is the third of the four people changes; issues point at people in the last. It needs `add-private-people-notes` first, so the owner's private notes are already apart from the notes agents see.

## What Changes

- `list_people`: people through an optional view, as `list_todos` takes one, so an agent finds someone by an identity as written (`@SamLee` finds `samlee`), searches names, emails and notes, or reads everyone.
- `add_person`: a person with a name and any of `email`, `github`, `linear_id`, `slack_id` and `notes`.
- `update_person`: change a person's name, identities or notes by id, `null` clearing an identity or the notes. Changing `notes` requires `if_updated_at`, the person's `updated_at` as read, so an agent cannot write over a newer edit.
- A person's private notes never pass through MCP: results leave them out and no tool takes them.
- The store takes a person's read time on an update as it takes an issue's, and refuses a person changed since as the new `person_stale`; `PATCH /api/people/{id}` takes `if_updated_at` as an issue patch does.
- The instructions add the people rule: look someone up before adding them, fill in ids as they are learned, and pass `updated_at` when changing notes.
- No delete, restore or purge over MCP, as for projects.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp`: nine tools in place of six; listing, adding and updating people; person results without private notes; write results for people; the people rule in the instructions.
- `people`: updating a person from the version read.
- `errors`: `person_stale`.
- `http-api`: `if_updated_at` on a person patch.

## Impact

- `internal/mcpserver`: a new `people.go` with the three tools and the person result; `Service` gains `store.People`; the instructions.
- `internal/store`: `PersonPatch` takes the read time, checked before anything changes.
- `internal/errs`: `PersonStale`.
- `internal/httpapi`: `if_updated_at` in the person patch body and the client.
- `README.md`: the people tools.
- No change to the command line; no new dependency.
