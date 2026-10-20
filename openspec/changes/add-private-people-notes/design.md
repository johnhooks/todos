## Context

See proposal.md for why. The `people` table has one `notes` column, which `personRow.fields()` records in history, the people view's search matches with name and email, and the command line (`--notes`) and the HTTP API (`notes`) read and write. No real person is stored yet, so a new column needs no data moved.

## Goals / Non-Goals

**Goals:**
- A place for what the owner keeps about someone that no agent ever reads, settled before MCP reaches people.

**Non-Goals:**
- The MCP tools themselves. `add-people-mcp` is revised after this so agents read and write `notes` and never `private_notes`.
- Private notes on issues or projects.

## Decisions

### A second column, named for what it keeps from agents

`private_notes TEXT NOT NULL DEFAULT ''` beside `notes`, added by migration `0008`. The name says which field is protected, so neither a person nor an agent's tools mistake which one stays home; `notes` keeps its name and becomes the shared field.

Alternative: rename `notes` to `private_notes` and add a shared `context`. It reads the same in a person record, but leaves the familiar word on the field agents cannot see, which is the field a future tool is likelier to expose by mistake.

### Search leaves private notes out

The people view's search keeps matching name, email and notes, and does not read `private_notes`. A search answers which people match, so matching private notes would let any caller of the search, an agent included, learn what they say. The owner reads them on the person.

### History records them

A change to private notes is recorded like any field, so the owner can see when and how they changed, through the HTTP API's history. No MCP tool reads history today; one added later has to leave the `private_notes` field out of the changes it returns, and the `people` spec's Private notes requirement says so.

### Command line

`--private-notes` on `person add` and `person edit`, read through the same standard input rule as `--notes`; both given `-` is a usage error, since standard input can be read once. `person show` prints them under `Private notes:`, after the notes; the list rows show neither.

## Risks / Trade-offs

- [A later tool exposes `private_notes` by accident] → It is named for it, it is left out of search, and the `people` spec says no tool serving an agent reads or writes it; `add-people-mcp` adds a test that its results carry no `private_notes`.
- [The owner cannot search private notes] → People are few, and `person show` prints them; a private search can come later if wanted.

## Tests

Following `docs/testing.md`, each layer tests only what it adds:

- `internal/store`: the Private notes scenarios and Search leaves out private notes in `people_test.go`; `TestFieldListsMatchColumns` covers the new column; `TestPersonTextValues` gains private notes with `\r\n` stored as `\n`.
- `internal/cli`: Private notes shown apart and Both notes from standard input in `people_test.go`.
- `internal/httpapi`: `private_notes` in the person's round trip and key list in `TestRecordsSurviveTheirJSON`, and clearing it with null in `TestPeopleRoutes`; the service contract test sets it, so the client is proven to carry it.
