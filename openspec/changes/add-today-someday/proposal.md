## Why

Agents now fill the list, and it holds more than a day's work: 74 items on the first evening, about 20 of them urgent or high, none with a due date. Nothing says which of them are for today, and nothing sets an item aside without forgetting it. So neither a person nor a page can see a day's plan without an agent drawing it up. This change adds Things' Today and Someday, so the list itself can say what today holds.

## What Changes

- **Today.** An open or waiting issue can be picked for today. A pick stays until the issue is closed, unpicked, set aside for Someday or snoozed, so unfinished picks carry over and show since when. Today is every picked issue, every issue due on or before today, and every issue whose snooze ends today.
- **Someday.** An open or waiting issue can be set aside for Someday: kept, with no date, and out of the list until it is brought back. Lists leave Someday issues out by default, as they leave out snoozed ones.
- Picking for today, setting aside for Someday and snoozing are three ways to say when an issue is for, so setting one clears the other two. Closing an issue clears its pick and its Someday mark, as it already clears its snooze. Picking or setting aside a closed issue is refused.
- **History.** Picks and Someday marks are recorded as issue fields, so history shows what was picked each day and what carried over.
- **The view.** New issue fields `today` and `someday`, and the default `someday` `is` false.
- **Schema.** The first migration that keeps data: `0002` adds two nullable columns to `issues`. Real items are stored now, so the working rule that edited `0001` in place ends here.
- **Command line.**
  - `todos today` lists Today, and `todos today <id>...` picks.
  - `todos someday` lists Someday, and `todos someday <id>...` sets aside.
  - `todos anytime <id>...` takes issues out of Today and Someday, back to the list.
  - `add` takes `--today` and `--someday`.
  - Listed and shown issues say when they are in Today or Someday.
- **HTTP API and MCP.**
  - Issue bodies and `add_todo` and `update_todo` take `today` and `someday` as booleans.
  - Issues carry `today_since` and `someday_since`.
  - `list_todos` names the new fields.
  - The instructions tell agents to pick for today or set aside only when the owner asks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `todo-store`: Today and Someday. This covers how they sit with snooze and closing, the `today` and `someday` fields, and the `someday` default.
- `list-query`: the issue defaults shown in a returned view include `someday`.
- `history`: picks and Someday marks are recorded as issue fields.
- `cli`: the `today`, `someday` and `anytime` commands, `--today` and `--someday` on `add`, Someday left out of `list`, and Today or Someday shown on issues.
- `http-api`: `today` and `someday` in issue bodies, and `today_since` and `someday_since` in issue responses.
- `mcp`: the new arguments on `add_todo` and `update_todo`, the fields named by `list_todos`, and the rule for picks in the instructions.

## Impact

- `internal/store`:
  - a new `migrations/0002_today_someday.sql`, and the header of `0001_initial.sql`;
  - issue writes and rules, the issue view, issue reads and history fields.
- `internal/cli`: the three new commands, the add flags, and issue output.
- `internal/httpapi`: issue request bodies, issue JSON and the client.
- `internal/mcpserver`: the `add_todo`, `update_todo` and `list_todos` schemas and descriptions, and the instructions.
- `README.md` and `docs/roadmap.md`, including the working rule on schema changes.
- An existing database is upgraded in place on first open, keeping its data. A binary built before this change refuses a database the new one has upgraded, so running sessions are restarted after the build. No new dependency.
