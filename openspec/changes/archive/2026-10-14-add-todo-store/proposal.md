## Why

Every later layer (CLI, MCP, web page) reads and writes the same list, so the whole data model and its rules are settled up front, in one change, and tested directly before anything is built on top. Deciding every relation now avoids a migration per idea later.

## What Changes

- A Go module with a `todos` binary entry point that does nothing yet beyond reporting its version; commands arrive with the CLI changes.
- A SQLite database file, by default `~/.local/share/todos/todos.db`, overridable with `TODOS_DB`, created on first open and migrated forward automatically.
- **Issues**, modelled loosely on Linear but for one person: a one-line title, markdown notes, a status (`open`, `waiting`, `done`, `dropped`), a priority (`urgent`, `high`, `medium`, `low`, or none), who it waits on, who it is owed to, a due date, a snooze date, where it was captured, and timestamps.
- **Sub-issues**: an issue may have a parent issue, to any depth. A task with steps is a parent with one sub-issue per step. Statuses do not cascade.
- **Projects**: a named group of issues from many places, with a description, a status (`active`, `paused`, `done`, `dropped`) and an optional target date. An issue belongs to at most one project; a new sub-issue takes its parent's project.
- **Labels**: flat names, many per issue, created on first use, matched ignoring case.
- **Links**: zero or more per issue to a GitHub pull or issue, Linear issue, Slack thread, local file or other URL, with a kind and canonical ref parsed from the URL. Columns for cached state (title, state, detail, checked time) exist and stay empty until the refresh change.
- **Comments**: timestamped notes added to an issue over time, separate from its notes.
- **Reading**: get one issue with everything attached; list issues filtered by status, text, due date, parent, project, label, person, priority and link ref, with snoozed issues hidden until their date.
- A Go store package exposing all of the above. Later changes call it; nothing outside Go uses it in this change.

Not in this change: the change log recording who changed what and why (`add-change-log`, next), relations other than parent and child (blocks, related), label colours or groups, refreshing link state, any user-facing command, MCP, the web page.

## Capabilities

### New Capabilities
- `todo-store`: the database, issues, sub-issues, statuses, priority, people, snoozing, comments, and reading and filtering issues.
- `projects`: projects, their statuses, and how issues belong to them.
- `labels`: labels and how they attach to issues.
- `issue-links`: links on issues and how a URL becomes a kind and ref.

### Modified Capabilities
None.

## Impact

- New Go module (`go.mod`, `cmd/todos`, `internal/store`) with one dependency, `modernc.org/sqlite`, a pure Go driver so builds need no cgo.
- A database file outside the repo; `*.db` is already ignored.
- A `Makefile` with `build` and `test`.
