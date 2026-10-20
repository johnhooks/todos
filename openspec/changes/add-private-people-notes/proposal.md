## Why

A person has one notes field, and the owner keeps two kinds of things about people: context an agent can use, such as who owns a service or how someone prefers reviews, and a manager's private view of someone, which must never land in an agent's conversation, where it can be kept, summarized or quoted into a ticket. One field cannot be both shared with agents and kept from them, so people get a second one before MCP reaches them.

## What Changes

- A person gains private notes, multi-line like notes, for the owner alone. `notes` stay the notes any client may read, agents included once `add-people-mcp` gives them people.
- Private notes are not matched by a search of people, so no search can reveal them; the owner reads them on the person.
- The command line takes `--private-notes` on `person add` and `person edit`, `-` reading them from standard input, and `person show` prints them under their own heading; `--json` carries `private_notes` when set.
- The HTTP API takes and answers `private_notes`, `null` clearing it in a patch.
- Every write to private notes is recorded in history, like any field of a person.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `people`: private notes, kept apart from notes and from search.
- `todo-store`: `Text values` names a person's private notes among the multi-line values.
- `cli`: `--private-notes`, and private notes in `person show` and `--json`.
- `http-api`: `private_notes` in person bodies and responses.

## Impact

- `internal/store`: a migration adding `private_notes` to `people`; the person record, patch and history fields.
- `internal/cli` and `internal/httpapi`: the flag, the output, the JSON form and the bodies.
- `openspec/changes/add-people-mcp`: revised after this, so agents read and write `notes` and never `private_notes`.
- No change to issues or MCP; no new dependency.
