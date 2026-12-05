# todos

A personal list of follow-ups, modelled loosely on Linear: issues and
sub-issues, projects, labels, links to pull requests, tickets and threads,
comments, priority and snooze. One SQLite file, read and written through a
single Go store, with a command line, an HTTP API and an MCP server for Claude
sessions in front of it, plus read-only Today, Backlog and Someday pages.
See `docs/roadmap.md` for what comes next.

```shell
make build   # ./todos
make dev     # todos serve under air, rebuilt and restarted on Go changes
make test    # go test ./...
make fmt     # gofmt -w cmd internal
make check   # formatting, lint and tests; run before committing
make fuzz    # fuzz link parsing and views, 30s each; FUZZTIME=5m for longer
```

`make check` needs golangci-lint v2 built with Go 1.27 or later:
`GOTOOLCHAIN=go1.27.2 go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`.
`make dev` needs air: `go install github.com/air-verse/air@latest`.

## Usage

```shell
todos person add "Sam Lee" --github @samlee --slack-id U0123ABCD
todos add "Reply on ABC-123" --due tomorrow --owed-to "sam lee" -p high
todos list                          # open, doing and waiting, not snoozed
todos today                         # every issue picked for today
todos add "Explore an idea" --status someday
todos list --status someday         # uncommitted possibilities
todos edit 4 --status someday       # set aside, clearing pick, snooze and waiting-on
todos edit 4 --status open          # promote to unpicked work
todos edit 4 --today                # pick it; --today=false unpicks it
todos start 4                       # doing now, which picks it; reopen sets it back to open
todos add "Send the notes" --today
todos list --person "sam lee" --json   # waiting on or owed to Sam Lee, as JSON
todos list --all --sort closed_at --desc --per-page 20 --page 2
todos show 4
todos edit 4 --due ""               # an empty value clears a field
todos wait 4 --on QA --on 3         # waits on these people, in place of whoever it did
todos edit 4 --owed-to ""           # owed to no one
todos done 4 7 --reason "merged in acme/repo#12"
todos comment 4 -                   # the comment from standard input
todos done 4 --reason shipped --comment "Released in 2.7.0"   # a comment attached to the change
todos edit 4 --comment "Pinged Sam"  # a comment alone
todos comment edit 12 "QA on Friday" # by the comment's id; history keeps the old text
todos comment rm 12                 # restore brings it back; purge --yes removes it for good
todos label 4 review
todos link 4 https://github.com/acme/repo/pull/12 https://linear.app/acme/issue/ABC-123
todos unlink 4 acme/repo#12         # by URL, path or ref
todos add "Review acme/repo#12" --link https://github.com/acme/repo/pull/12
todos relate 7 --blocked-by 4       # or --blocks, --related, --duplicate-of
todos list --blocked                # waiting on a blocker that is not done or dropped
todos rm 4                          # restore brings it back; purge --yes ends it
todos project add Billing --target 2026-11-30   # given the next of Live's clip colours
todos add "Draft plan" --project billing
todos person show "sam lee"         # with what waits on them and what is owed to them
todos person edit "sam lee" --email sam@example.com --email sam@home.example   # their whole list of emails
todos person edit "sam lee" --github ""   # no GitHub login
todos person list --github samlee   # by any of their ids, as written; or --email, --linear-id, --slack-id
todos person edit "sam lee" --notes -   # notes from standard input; agents may read them
todos person edit 3 --private-notes "Ready for a lead role"   # for you alone, never given to an agent
```

Today is what you picked, all of it on one page. A pick stays until the issue
is unpicked, snoozed, set aside as someday, or closed. `todos today` shows a pick's day
only once it has carried over from an earlier day, so what keeps carrying over is plain;
`todos list` and `todos show` always show it. Picking and snoozing clear each other.

The application shell has a left menu for `/today`, `/backlog` and `/someday`,
with the issue list filling the area beside it. On narrow screens the labelled
menu sits above the list. Keyboard users can skip directly to the issues. Backlog is live,
open, unsnoozed work not picked for Today, including blocked work. Someday is
uncommitted possibilities, with direct dependent issue IDs and titles shown.
Both lists have GET search, project/person filters and 30 rows per page. Each row
ends with small icon actions: copy context puts the issue, with its notes, links,
relations and comments, on the clipboard as markdown to start a thread about it
with an agent (`/issues/{id}/context` serves the same text); a Backlog row also
offers pick, which moves it into Today, and a Today row offers unpick unless it is
doing; the priority badge opens a menu of the five priorities. Pick, unpick and a
priority choice are form posts that work without script (with it, htmx swaps just the
list) and record the entry point `web`. Every other web control is read-only; use the CLI, HTTP API or
MCP to change records. Someday
still blocks unfinished dependents; changing it never moves related issues.
Default issue lists and project/label current-work counts exclude someday;
`--all` and explicit status queries include it. No scheduling is introduced.

Upgrading opens the existing database with migration `0006_someday.sql`, preserving
its data and ID sequence. Restart every older `todos serve` and stdio MCP process
before using the new binary against that database, then reconnect MCP clients so
they receive the updated status schema and instructions. Do not recreate the database.

Comments need no migration. After upgrading, restart `todos serve` and stdio MCP
processes and reconnect MCP clients so they see `add_comment`, `update_comment`
and the new `update_todo` and `get_todo` arguments.

Issues wait on and are owed to people, kept as records: add someone with
`todos person add` before putting them on an issue. `--wait-on`, `--owed-to`,
`--on` and `--person` take a person's id or name, and the first three repeat.
Purging a person takes them off every issue, and an issue left waiting on no
one becomes open.

A person can have any number of emails, GitHub logins, Linear ids and Slack
ids, each naming them alone. `--email`, `--github`, `--linear-id` and
`--slack-id` repeat, and on `person edit` they replace that whole list; one
empty value clears it.

Every list is a view: filters, a sort and a page, in a shape inspired by
WordPress DataViews. `list`'s flags build one; `--view` takes one whole as
JSON, inline or `-` for standard input, and `--json` prints the page with the
view as applied, ready to pass back:

```shell
echo '{"filters":[{"field":"priority","operator":"is_any","value":["urgent","high"]}],
       "sort":{"field":"due_on","direction":"asc"},"per_page":20}' | todos list --view -
```

Every command takes `--json`, and writes take `--reason`, which is kept in the
issue's history. `todos --help` lists the commands and `todos --version`
prints the version. Exit codes: 0 on success, 1 when the store rejects or
fails a command, 2 for a usage error. With `--json` an error carries a code,
such as `issue_not_found` or `project_deleted`; `docs/errors.md` explains them.

The database lives at `~/.local/share/todos/todos.db`. Set `TODOS_DB` to use
another file. The log, `todos.log`, is JSON lines in the same directory;
`TODOS_LOG_LEVEL` sets its level (`debug`, `info`, `warn`, `error`; default
`info`).

`make backup` copies the database to `~/Documents/backups/todos-<date>/todos.db`
(set `BACKUP_DIR` for another folder) with SQLite's online backup, so it is safe
while `todos serve` runs. Copying `todos.db` by hand is not: the file can disagree
with its `-wal` file.

## Serving the API

`todos serve` serves the database over a JSON HTTP API, on `127.0.0.1:8090`
unless `--addr` names another address. Until sign-in exists it listens only on
this machine and refuses any other address. An interrupt stops it after the
requests in flight finish.

It also serves the Today page at `/today`, where `/` sends a browser: every
issue picked for today with its details, its links and its notes.
The pages follow the system's light or dark setting. `/design` shows the palette
and every part of the pages in each of its variations, from made-up issues, for
checking a change to how they look, and links to experiments: concepts tried out
before they become parts.

With `TODOS_SERVER` set, for example to `http://127.0.0.1:8090`, every other
command sends its work to that server instead of opening a database file, with
the same output and exit codes. It must be `https` unless the server is on
this machine.

The routes take and return JSON with the command line's snake_case names.
Every write takes an optional `reason`, and `via` to name where it came from
(`api` by default); a purge answers 204:

```text
GET  /healthz                                          ok and the schema version
GET  /api/issues  /api/projects  /api/people  /api/history   lists, through ?view=
POST /api/issues                                       title, ..., waiting_on and owed_to as person ids, source, links
GET  PATCH DELETE /api/issues/{id}                     null in a PATCH clears a field; comment adds one with the change
POST /api/issues/{id}/restore  /api/issues/{id}/purge
GET  /api/issues/{id}/history                          ?view=
POST /api/issues/{id}/comments                         body
PATCH /api/comments/{id}                               body, optional if_revision (the issue's)
DELETE /api/comments/{id}
POST /api/comments/{id}/restore  /api/comments/{id}/purge
PUT  DELETE /api/issues/{id}/labels/{name}
GET  /api/labels                                       with open_issues
POST DELETE /api/issues/{id}/links                     url to add, link (URL, path or ref) to remove
POST /api/issues/{id}/relations                        kind (blocks, blocked_by, related, duplicate_of), issue_id
DELETE /api/issues/{id}/relations/{other}
POST /api/projects                                     name, description, status, target_on
GET  PATCH DELETE /api/projects/{id}
POST /api/projects/{id}/restore  /api/projects/{id}/purge
GET  /api/projects/named/{name}                        ignoring case, deleted or not
POST /api/people                                       name, email, github, linear_id, slack_id (each an array), notes, private_notes
GET  PATCH DELETE /api/people/{id}
POST /api/people/{id}/restore  /api/people/{id}/purge
GET  /api/people/named/{name}                          ignoring case, deleted or not
```

Issue and person records carry an integer `revision`. A `PATCH` may give
`if_revision`, the revision the caller read. The store compares it inside the
same SQLite write transaction as the edit. A mismatch returns 409 with code
`issue_stale` or `person_stale` and field `if_revision`, without changing data
or history. Reread the record and re-evaluate the edit before retrying.

Revisions advance for effective changes to the record and its owned data,
including an issue's comments (added, edited, deleted, restored or purged),
labels, links and relations, and delete/restore.
They do not version the entire linked graph. No-ops keep their revision;
compound changes may advance it more than once. Timestamps keep second precision.
The old `if_updated_at` field is rejected: upgrade clients and server together
and restart MCP sessions to refresh tool schemas. Before any upgraded process
opens the database, stop all old `todos serve`, `todos mcp` and development
processes that use it. Already-running old processes can still write without
advancing revisions; the schema-version check only rejects them at startup.
Install the new binary and restart those processes before resuming writes.

## MCP

`todos serve` also serves MCP at `/mcp`, for Claude sessions, behind the same
checks as the API. It is stateless, so a session keeps working when the server
restarts. Register it once for every project:

```shell
claude mcp add --scope user --transport http todos http://127.0.0.1:8090/mcp
```

`todos mcp` serves the same tools over standard input and output, for a client
that launches its server, so nothing needs to be running. It reaches the list
as every command does, the database `TODOS_DB` names or the server
`TODOS_SERVER` names, and prints nothing but protocol on standard output:

```shell
claude mcp add --scope user todos -- /path/to/todos mcp
```

In a client's JSON configuration that is
`{"command": "/path/to/todos", "args": ["mcp"], "env": {"TODOS_DB": "/path/to/todos.db"}}`.
A stdio session runs the binary it launched until the client starts it again.

The tools read and write the list; results are the HTTP API's JSON, and every
write answers with the issue as `get_todo` reads it, or the person as
`list_people` shows them:

```text
list_todos   the list, through an optional view, as --view takes one
get_todo     one issue by id, with its parent, sub-issues, links, comments and relations; history true adds its trail
add_todo     a new issue with its links and labels, project by name, people by id; waiting_on alone makes it waiting
update_todo  the fields given, null clearing one; needs if_revision; today picks or unpicks; comment explains the change; add_labels and remove_labels change labels in the same write
add_comment     a comment on an issue: an event, with its date and link; needs no if_revision
update_comment  a comment's new text, to correct it; needs the issue's if_revision
add_link     a URL or path on an issue
remove_link  a link by URL, path or ref
list_labels  every label with the number of open, doing and waiting issues carrying it
add_label    a label on an issue; needs no if_revision
remove_label a label off an issue; needs no if_revision
list_people    people, through an optional view; find someone by email or id
add_person     a new person with any ids known and shared notes
update_person  name, ids or notes, null clearing one; ids and notes need if_revision
```

Labels are created the first time one is added, so a misspelled name makes a new
label: a session calls `list_labels` first and reuses what exists. Names equal
ignoring case, in any script, are one label (É and é, not é and e) and the first spelling is kept. A name is one
line of text with no control characters and no length limit. Adding a label an issue
has, or removing one it does not carry, changes nothing; removing a label that does
not exist is refused as `label_not_found`. `add_labels` and `remove_labels` on
`update_todo` are applied in the same write as the other fields, under its
`if_revision`: a bad name changes nothing, and a name in both lists is refused. There
is no argument that replaces the whole set. Label changes show in the `history`
trail, a write that only touched labels as a `labels` entry.

A person's private notes never pass through MCP: no result carries them and no
tool takes them. Their `notes` are what the owner shares with agents.

Writes record entry point `mcp`, or `mcp:<source>` when `add_todo`, `update_todo`,
`add_comment` or `update_comment` is given the session's directory as `source`,
and take an optional `reason`. MCP never deletes a comment; the command line and
the HTTP API do. `update_todo`
requires the `revision` the agent last read, so a change made since, from any
entry point, is never silently replaced; the agent rereads the issue and
re-evaluates its intended edit.

Under `make dev` a session stays connected while air rebuilds and restarts the
server, which keeps running the last good build when one fails. A tool added or
removed reaches a session once it reconnects (`/mcp`); a changed description,
schema or instructions only a new conversation.

The server sends its own instructions, so a session needs no `CLAUDE.md` entry
to use it. They hold the capture rule, when and how an agent adds an item, in
`internal/mcpserver/server.go`.

The module needs Go 1.27; an older `go` downloads that toolchain on its own.
