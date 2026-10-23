## Why

Agents now fill the list, and it holds more than a day's work: 74 items on the first evening, about 20 of them urgent or high. Nothing says which of them are for today, so neither a person nor a page can see a day's plan without an agent drawing it up. This change adds a pick for today, cut to the core of Things' Today, so the list itself says what today holds and what keeps carrying over.

## What Changes

- **A pick for today.** An open or waiting issue can be picked for today. The pick records the day it was made and stays until the issue is unpicked, snoozed or closed, so a pick that carries over shows since when. Picking a closed issue is refused.
- **Today is the picks, nothing else.** Due dates and snoozes do not put an issue in Today. Today is listed whole, never a page at a time: a Today long enough to page is a plan gone wrong.
- Picking and snoozing say opposite things about today, so each clears the other, and a write that does both is refused. Closing clears the pick, as it already clears a snooze.
- **History** records each pick as an issue field, so what was picked each day, and what carried over, can be read back later.
- **The view** gains an issue field, `today`. The defaults are unchanged.
- **Schema.** The first migration that keeps data: `0002` adds one nullable column to `issues`. Real items are stored now, so the working rule that edited `0001` in place ends here.
- **Command line.** `todos today` lists every pick and does nothing else. Picking is a field like any other: `add --today` picks a new issue, `edit --today` picks one and `edit --today=false` unpicks it. Listed and shown issues show the day they were picked.
- **HTTP API and MCP.** Issue bodies, `add_todo` and `update_todo` take `today` as a boolean, and issues carry `today_since`. `list_todos` names the field. The instructions tell agents to pick for today only when the owner asks.

Someday, and estimates with a time log, are options under "Later" on the roadmap.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `todo-store`: picking for today, how a pick sits with snoozing and closing, and the `today` field.
- `history`: picks are recorded as an issue field.
- `cli`: the `today` command, `--today` on `add` and `edit`, and the pick shown on issues.
- `http-api`: `today` in issue bodies and `today_since` in issue responses.
- `mcp`: `today` on `add_todo` and `update_todo`, the field named by `list_todos`, and the rule for picks in the instructions.

## Impact

- `internal/store`:
  - a new `migrations/0002_today.sql`, and the header of `0001_initial.sql`;
  - issue writes and rules, the issue view, issue reads and history fields.
- `internal/cli`: the `today` command, the `add` and `edit` flags, and issue output.
- `internal/httpapi`: issue request bodies, issue JSON and the client.
- `internal/mcpserver`: the `add_todo`, `update_todo` and `list_todos` schemas and descriptions, and the instructions.
- `README.md` and `docs/roadmap.md`, including the working rule on schema changes.
- An existing database is upgraded in place on first open, keeping its data. A binary built before this change refuses a database the new one has upgraded, so running sessions are restarted after the build. No new dependency.
