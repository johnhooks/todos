## Context

See proposal.md for why, and the deltas for the behaviour. `internal/mcpserver` registers each tool with `add`, reads arguments strictly with `read` and `optional[T]`, builds input schemas with `objectSchema`, and answers with the HTTP API's JSON through `httpapi.EncodeIssue` and `EncodeIssues`. `list_todos` takes its description and schema from `issueFields`, one list of filterable fields, and a test filters on each. The tools reach the list through `mcpserver.Service`, which embeds `store.Issues`, `store.Links` and `store.Projects`. After `add-private-people-notes`, a person has `notes`, which any client may read, and `private_notes`, which the people search never reads. `update_todo` guards against writing over a newer change with `if_updated_at`, which the store checks in the write's transaction (`unchangedSince`).

## Goals / Non-Goals

**Goals:**
- An agent can seed people, keep their ids current, and read and add to the notes the owner shares, without ever seeing or touching private notes, and without writing over the owner's newer notes.

**Non-Goals:**
- Deleting, restoring or purging people over MCP.
- Using people in the capture rule for `waiting_on` and `owed_to`; that comes with `link-issues-to-people`.
- A read time on the command line's `person edit`; the owner edits one person at a time and sees the result.

## Decisions

### A person result without private notes

`internal/mcpserver/people.go` holds `personResult`, the HTTP API's person in the same names and forms with no `private_notes` field, and the page of them. Both are written in the package rather than taken from `httpapi`, whose person always carries private notes, as the HTTP API's `Responses` requires. A test compares `list_people`'s items with `GET /api/people`'s with `private_notes` taken out, so the two forms cannot drift apart.

Alternative: clear `PrivateNotes` and use the HTTP API's encoder. It would answer `"private_notes": ""`, telling an agent the person has none, which is false, and naming a field it must not use.

### Search allowed

`list_people` takes `search` as `list_todos` does: the store's people search matches name, email and notes and never private notes, so a search reveals nothing kept from agents.

### One list of people fields

`peopleFields` names the fields a view can filter people on (`email`, `github`, `linear_id`, `slack_id`, `created_at`, `updated_at`, `deleted`) with their operators, and builds `list_people`'s description and schema, as `issueFields` builds `list_todos`'s.

### A read time when notes change

The store's `PersonPatch` gains `IfUpdatedAt`, checked as `IssuePatch`'s is, in the write's transaction before anything changes, refusing a person changed since as `person_stale` naming `if_updated_at`. `PATCH /api/people/{id}` takes `if_updated_at` and the HTTP client sends it, as for issues, so the client still implements `People` whole.

`update_person` requires it only when the call sets or clears `notes`. Notes are prose an agent reads, edits and writes back whole, so it can hold them while the owner edits them; ids are facts from the services, where the later write is the right one, so filling in an id stays one call. A call changing only ids may still give a read time, which the store then checks.

Alternatives: always require it, as `update_todo` does, which makes every id an extra read; or compare times in the tool before writing, which leaves a window between the read and the write.

### Arguments

`add_person` and `update_person` read their arguments as the issue tools do: unknown keys, repeated keys and wrong types are refused naming the key. Identities and `notes` are `optional[string]` marked clearable, so null clears them; `name` and `if_updated_at` refuse null. `private_notes` is not in either schema, so it is refused as an unknown argument.

### Instructions

The people rule is a few sentences after the capture rule: look someone up with `list_people` first, add with `add_person` only when no one matches, fill in ids with `update_person`, and pass `updated_at` when changing notes, reading again on `person_stale`. The instructions stay under 2 KB, which a test already checks.

## Risks / Trade-offs

- [An agent adds the same person twice under two spellings of a name] → Names are unique ignoring case, and each id is unique, so a second add with the same email or id is refused as `person_exists`; the instructions say to look up first.
- [An agent writes notes the owner did not want shared] → The shared field is named `notes` and the protected one `private_notes`; what the owner keeps from agents goes in the second, which no tool reads.

## Tests

Following `docs/testing.md`, each layer tests what it adds:

- `internal/store`: the people read time's two scenarios in `people_test.go`; `person_stale` gets its HTTP status from its kind, which `TestEveryCodeHasAStatus` already checks.
- `internal/httpapi`: Stale person patch in `TestPeopleRoutes`; the service contract test refuses a stale person update, proving the client sends the read time.
- `internal/mcpserver`: a new `people_test.go` with the `Listing people`, `Adding a person` and `Updating a person` scenarios, `A person without private notes` against the HTTP API, and a filter on each field the description names; `server_test.go` with the tool list, the annotations and `People rule sent`.
