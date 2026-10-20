## 1. Store

- [x] 1.1 Add migration `0008` with `private_notes` on `people`, and `PrivateNotes` on `Person`, `NewPerson`, `PersonPatch` and `personRow` and its `fields()`, checked as multi-line text; verify `TestFieldListsMatchColumns` covers the column and `TestPersonTextValues` stores `\r\n` in private notes as `\n`
- [x] 1.2 Verify the Both kinds of notes, Clearing private notes and Private notes in history scenarios, and that a search matching only private notes returns nobody (Search leaves out private notes)

## 2. HTTP API

- [x] 2.1 Add `private_notes` to the person JSON, bodies and client; verify `TestRecordsSurviveTheirJSON` round-trips it and names the key, `TestPeopleRoutes` clears it with null, and the service contract test's person carries it

## 3. Command line

- [x] 3.1 Add `--private-notes` to `person add` and `person edit`, refuse `-` for both notes at once, print them under `Private notes:` in `person show`, and carry `private_notes` in `--json`; verify the Private notes shown apart and Both notes from standard input scenarios

## 4. Wrap up

- [x] 4.1 Add `--private-notes` to the README's person example and routes, and the change to `docs/roadmap.md` before `add-people-mcp`; verify both read correctly
- [x] 4.2 Run `make check`; verify it passes
