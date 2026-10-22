## Why

Who an issue waits on and who it is owed to are free text, so "Sam" and "Sam Lee" are two people to the list, an issue can name only one of each, and nothing ties them to the people records the last three changes built. With people in place, an issue can point at them: one person is the same person on every issue, a review can wait on two reviewers, and a person can be looked up with everything that waits on them.

## What Changes

- **BREAKING**: `waiting_on` and `owed_to` become sets of people in place of text, kept in a new `issue_people` table with the role `waiting_on` or `owed_to`. The text columns go. The schema is edited in place in `0001_initial.sql`, so local databases are recreated.
- Each is edited as a whole set: a write gives the full list, and an empty list clears it. The fields keep their names everywhere; in requests they take person ids, and in results they are lists of people, each with an id and a name.
- The waiting rule holds as before: a waiting issue waits on at least one person, and leaving `waiting` clears who it waits on.
- A person newly put on an issue must exist and must not be deleted. A deleted person already on an issue stays on it until they are purged. Purging a person takes them off every issue, and an issue left waiting on no one becomes `open`.
- The `person` filter takes a person id.
- Command line: `--wait-on`, `--owed-to` and `wait --on` are repeatable and take an id or a name. A name that matches no one is refused, so "QA" must be a person to be waited on. `list --person` takes an id or a name. `person show` lists the open and waiting issues that wait on the person or are owed to them.
- HTTP API and MCP: `waiting_on` and `owed_to` take lists of person ids. `add_todo` given people to wait on and no status adds the issue as waiting, as `todos add --wait-on` does. The MCP instructions say to find people with `list_people` first and to add them when no one matches.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `todo-store`: an issue waits on and is owed to people. This covers the waiting rule over a set, which people may be put on an issue, and the `person` filter by id. Who an issue waits on and who it is owed to leave the text rules.
- `people`: a purge takes the person off every issue.
- `history`: people on an issue are recorded as lists of ids, and a person purge records each issue it changes.
- `cli`: repeatable people flags by id or name, `list --person` by id or name, and the issues listed on `person show`.
- `http-api`: `waiting_on` and `owed_to` as lists of ids in, and lists of people out.
- `mcp`: `add_todo` and `update_todo` take lists of ids, `add_todo` makes an issue waiting from `waiting_on` alone, the `person` filter takes an id, and the instructions give the rule for finding people.

## Impact

- `internal/store`:
  - `migrations/0001_initial.sql`: the `issue_people` table; the `waiting_on` and `owed_to` columns go.
  - Issue writes, reads and the `person` filter.
  - Issue purge and person purge.
  - The issue invariants.
- `internal/cli`: the add, edit, wait and list flags; issue output; `person show`.
- `internal/httpapi`: issue request bodies, issue JSON and the client.
- `internal/mcpserver`: the `add_todo` and `update_todo` schemas and arguments, and the instructions.
- `README.md` and `docs/roadmap.md`.
- Local databases must be recreated. No new dependency.
