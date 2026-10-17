# Roadmap

What we are building and in what order. OpenSpec tracks each change; this file is the
layer above it: the goal, the phases, and which change comes next. Update it when a
change is proposed, archived, or the plan moves.

## Goal

One place for the follow-ups that come out of reviews, investigations and
conversations, so they are not forgotten. Each item says what to do, links to where it
came from, and shows whether it is waiting on someone else.

Done when:

- any Claude session, in any repo, can add an item in one call and read the list back;
- each morning the list shows what is owed, to whom, and what is waiting on someone else.

## Decisions

- Go, one binary: `todos`.
- SQLite in a local file (`~/.local/share/todos/todos.db` by default); nothing personal
  in the repo.
- Built in layers: data, then CLI, then MCP, then web. Each layer uses only the ones
  below it.
- MCP over stdio: each Claude session starts `todos mcp`, so capture does not depend on
  a background server.
- The list holds issues, modelled loosely on Linear: sub-issues, projects, labels,
  links, comments, priority and snooze. A task with steps is a parent issue with
  sub-issues; statuses do not cascade.
- Every change is recorded as history in the database, in the same transaction, with
  where it came from and an optional reason. Diagnostics go to a log file beside the
  database.
- Link state (merged, closed, new replies) is refreshed by Claude with the access it
  already has; the app holds no Slack, Linear or GitHub credentials and never writes
  to them.
- Start simple. Look and feel are refined once the list is in daily use.

## Phases

Status: `next`, `planned`, `proposed`, `in progress`, `done`.

### 1. Data

| Change | Covers | Status |
|---|---|---|
| `add-todo-store` | The whole data model: issues and sub-issues, projects, labels, links (with URL parsing), comments, priority, snooze, who it waits on and is owed to | done |
| `add-delete` | Soft delete, restore and purge for issues (with their sub-issues), projects and comments; deleted records hidden from reads and counts | done |
| `add-history` | Every write recorded as a changeset of old and new values, entry point and optional reason; history read per issue, per project or since a time; purge erases it | done |
| `add-log` | Structured JSON log file beside the database: every operation with its outcome and duration, internal errors with their detail, no record content; `TODOS_LOG_LEVEL` | done |
| `fix-link-label-ids` | Link and label ids never reused, with a migration that keeps existing ids and data | done |

### 2. CLI

| Change | Covers | Status |
|---|---|---|
| `add-cli-issues` | cobra CLI: `todos add`, `list`, `show`, `edit`, `done`, `drop`, `reopen`, `wait`; comments and labels; `rm`, `restore`, `purge`; `todos project` commands; text or `--json` output | done |
| `add-list-query` | One view for every list, in the DataViews shape: fixed filter fields and operators, sorting, paging with totals; `list --sort`, `--page`, `--per-page` and `--view`; history read the same way | done |
| `add-issue-relations` | Blocks, related and duplicate-of between issues; derived blocked state and `list --blocked`; relations in `show`, list output and history; `todos relate` and `unrelate` | done |
| `fix-dependency-loops` | Reject blocking loops through preserved relations on deleted issues, so restore cannot introduce a new loop | done |
| `add-project-views` | Projects listed through a view: fixed fields, sorting, paging and search; deleted projects as a filter; `project list` takes the same view flags as `list` | done |
| `add-cli-links` | `todos link` and `unlink`; `todos add --link`; stricter link recognition and one rule for matching a URL or ref | done |
| `harden-views` | Views the store can't run are rejected as invalid, not internal errors: limits on filters, values and search, paging that can't overflow, exact JSON keys and typed values; large pages load in chunks | done |
| `fix-text-input` | Invalid UTF-8, control characters and invisible-only text rejected on input; text output escapes anything that could drive the terminal | done |
| `fix-names` | Unicode case folding for project and label names, search and person; numeric project names; lookup by name and by id agree | done |
| `polish-cli-errors` | `--json` errors wherever the flag appears; help without side effects; one JSON error for several ids; plain messages; `relate` help; `project show` lists snoozed issues | done |
| `fix-view-limit-defaults` | A list's default filters do not count toward the view limits, so a view returned as applied can always be passed back | done |
| `import-todo-md` | `todos import TODO.md`; the app becomes the real list and `TODO.md` is retired | next |

The CLI testing on 2026-10-15 found issues the four changes after `add-cli-links` fix.
They come before `import-todo-md`, one at a time in the order listed:
`add-cli-links`, `harden-views`, `fix-text-input`, `fix-names`, `polish-cli-errors`.
`add-cli-links` and `polish-cli-errors` both change the cli spec's JSON output
requirement, so the second to be archived merges the first's text.

### 3. Worker

The app moves to a Cloudflare Worker in TypeScript, with everything in one Durable
Object's SQLite database; `docs/plans/mcp-server.md` says why. The Go app stays as the
reference until the port matches its specs. The Decisions above still describe the Go
plan and are rewritten in their own change.

| Change | Covers | Status |
|---|---|---|
| `add-worker-scaffold` | `worker/`: the `Workspace` Durable Object with the whole schema; issues, projects, labels, comments and history in hexagonal layers; a local HTTP API; Worker checks in `make check` | done |
| `port-list-query` | Views for issues, projects and history as `list-query` describes; strict JSON for views; a `TIME_ZONE` setting for days | done |
| `port-store-parity` | The rest of the Go store: links with a `HOME` setting for `~/` paths, relations and blocked issues, deleting, restoring and purging issues, comments and projects, moving issues between parents, project updates and lookups, the label list, and their RPC methods and HTTP routes | done |

### 4. MCP

| Change | Covers | Status |
|---|---|---|
| `add-mcp-server` | `todos mcp` over stdio; `list_todos` taking a view, `get_todo`; registration and the global capture rule documented | planned |
| `add-mcp-write` | `add_todo`, `update_todo`, `add_link`, `remove_link` | planned |
| `add-link-refresh` | `stale_links`, `record_link_state`, the `/todos-refresh` skill | planned |

### 5. Web

| Change | Covers | Status |
|---|---|---|
| `add-web-list` | htmx page: Open, Waiting by person, Done today; search through the view | planned |
| `add-web-actions` | Quick add with pasted URLs; done, wait, drop inline; notes with tickable checkboxes | planned |

## Later

- Full-text search with word matching and ranking, behind the view's `search`.
- Feed the day's history into an end-of-day summary.
- Run `/todos-refresh` on a schedule.
- Theming and a considered visual design.
- Create the database file readable only by its owner, as the log already is.
- Keep long titles from pushing the list's details off-screen.

## Out of scope

Other users, sharing, sync between machines, mobile, notifications, writing to Slack,
Linear or GitHub.

## Working rules

- Changes are scaffolded one at a time when their phase comes up, so later decisions
  can still reshape them.
- Specs and tests use made-up examples (`acme/repo#12`, `ABC-123`), never real names,
  tickets or PRs.
