## Why

`todos today` prints `picked <day>` on every pick, so a pick made this morning and one that has carried over for a week look alike at a glance. The pages show a pick's day only once it has carried over, in the issue panel and on the issue page, which points straight at what is piling up. The terminal should say the same.

## What Changes

- `todos today` shows a pick's day only when that day is before today. A pick made today shows no day: every issue it lists is picked, so the day adds nothing until it is old.
- Unchanged: `todos list` keeps the day on every pick, since in a mixed list it is the only sign an issue is picked; `todos show` keeps `Today: since <day>`; and `--json` keeps `today_since` on every pick.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli`: the Today requirement shows a pick's day only when it has carried over.

## Impact

- `internal/cli/status.go`: the rows `todos today` prints.
- `internal/cli/issues_test.go`: `TestToday`.
- `README.md`: the paragraph on Today.
- `docs/roadmap.md`: the change in the web phase.
- No change to the store, the HTTP API or MCP.
