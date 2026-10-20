# todos

A personal list of follow-ups, modelled loosely on Linear: issues and
sub-issues, projects, labels, links to pull requests, tickets and threads,
comments, priority and snooze. One SQLite file, read and written through a
single Go store, with a command line, an HTTP API and an MCP server for Claude
sessions in front of it. A web page comes next; see `docs/roadmap.md`.

```shell
make build   # ./todos
make dev     # todos serve under air, rebuilt and restarted on Go changes
make test    # go test ./...
make fmt     # gofmt -w cmd internal
make check   # Go and Worker checks and tests; run before committing
make fuzz    # fuzz link parsing and views, 30s each; FUZZTIME=5m for longer

make worker-install   # the Worker's dependencies, with pnpm
make worker-dev       # the Worker on http://localhost:8787
```

`worker/` is a Cloudflare Worker port of the store, parked as a reference since
the app came back to Go (see `docs/plans/mcp-server.md`): TypeScript, with the
list in one Durable Object's SQLite database. It needs Node 22 and pnpm. Its
lists take the same view as the CLI's `--view`, as JSON in the `view` parameter:
`GET /api/issues?view={"filters":[{"field":"status","operator":"is","value":"waiting"}]}`,
URL-encoded, and likewise `/api/projects` and `/api/history`. `TIME_ZONE` in
`worker/wrangler.jsonc` names the IANA zone whose days date filters and snoozes
use; it is UTC unless changed. `HOME` names the home directory a `~/` path link
is read under, since the Worker has none of its own; while it is empty, give
links as absolute paths.

Its routes take and return JSON with the CLI's snake_case names. Every write
takes an optional `reason`, and a purge, which needs the record deleted first,
answers 204:

```text
GET  /api/issues  /api/projects  /api/history          lists, through ?view=
POST /api/issues                                       title, ..., parent_id, source, links
GET  PATCH DELETE /api/issues/:id                      PATCH takes parent_id
POST /api/issues/:id/restore  /api/issues/:id/purge
GET  /api/issues/:id/history                           ?view=
POST /api/issues/:id/comments                          body
DELETE /api/comments/:id
POST /api/comments/:id/restore  /api/comments/:id/purge
PUT  DELETE /api/issues/:id/labels/:name
GET  /api/labels                                       with open_issues
POST DELETE /api/issues/:id/links                      url to add, link (URL, path or ref) to remove
POST /api/issues/:id/relations                         kind (blocks, blocked_by, related, duplicate_of), issue_id
DELETE /api/issues/:id/relations/:other
POST /api/projects                                     name, description, status, target_on
GET  PATCH DELETE /api/projects/:id
POST /api/projects/:id/restore  /api/projects/:id/purge
GET  /api/projects/named/:name                         ignoring case, deleted or not
```

`make check` needs golangci-lint v2 built with Go 1.27 or later:
`GOTOOLCHAIN=go1.27.2 go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`.
`make dev` needs air: `go install github.com/air-verse/air@latest`.

## Usage

```shell
todos add "Reply on ABC-123" --due tomorrow --owed-to Sam -p high
todos list                          # open and waiting, not snoozed
todos list --person sam --json      # waiting on or owed to Sam, as JSON
todos list --all --sort closed_at --desc --per-page 20 --page 2
todos show 4
todos edit 4 --due ""               # an empty value clears a field
todos wait 4 --on QA
todos done 4 7 --reason "merged in acme/repo#12"
todos comment 4 -                   # the comment from standard input
todos label 4 review
todos link 4 https://github.com/acme/repo/pull/12 https://linear.app/acme/issue/ABC-123
todos unlink 4 acme/repo#12         # by URL, path or ref
todos add "Review acme/repo#12" --link https://github.com/acme/repo/pull/12
todos relate 7 --blocked-by 4       # or --blocks, --related, --duplicate-of
todos list --blocked                # waiting on an open or waiting blocker
todos rm 4                          # restore brings it back; purge --yes ends it
todos project add Billing --target 2026-11-30
todos add "Draft plan" --project billing
```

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

## Serving the API

`todos serve` serves the database over a JSON HTTP API, on `127.0.0.1:8090`
unless `--addr` names another address. Until sign-in exists it listens only on
this machine and refuses any other address. An interrupt stops it after the
requests in flight finish.

With `TODOS_SERVER` set, for example to `http://127.0.0.1:8090`, every other
command sends its work to that server instead of opening a database file, with
the same output and exit codes. It must be `https` unless the server is on
this machine.

The routes take and return JSON with the command line's snake_case names.
Every write takes an optional `reason`, and `via` to name where it came from
(`api` by default); a purge answers 204:

```text
GET  /healthz                                          ok and the schema version
GET  /api/issues  /api/projects  /api/history          lists, through ?view=
POST /api/issues                                       title, ..., parent_id, source, links
GET  PATCH DELETE /api/issues/{id}                     null in a PATCH clears a field
POST /api/issues/{id}/restore  /api/issues/{id}/purge
GET  /api/issues/{id}/history                          ?view=
POST /api/issues/{id}/comments                         body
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
```

An issue `PATCH` may give `if_updated_at`, the issue's `updated_at` as the
caller read it. If the issue has changed since, by any write, a comment, label,
link or relation included, the patch is refused with 409 and code
`issue_stale`, and nothing changes.

## MCP

`todos serve` also serves MCP at `/mcp`, for Claude sessions, behind the same
checks as the API. It is stateless, so a session keeps working when the server
restarts. Register it once for every project:

```shell
claude mcp add --scope user --transport http todos http://127.0.0.1:8090/mcp
```

The tools read and write the list; results are the HTTP API's JSON, and every
write answers with the issue as `get_todo` reads it:

```text
list_todos   the list, through an optional view, as --view takes one
get_todo     one issue by id, with its parent, sub-issues, links, comments and relations
add_todo     a new issue with its links, project by name
update_todo  the fields given, null clearing one; needs if_updated_at
add_link     a URL or path on an issue
remove_link  a link by URL, path or ref
```

Writes record entry point `mcp` and take an optional `reason`. `update_todo`
requires the `updated_at` the agent last read, so a change made since, from any
entry point, is never silently replaced; the agent reads the issue again.

Under `make dev` a session stays connected while air rebuilds and restarts the
server, which keeps running the last good build when one fails. A tool added or
removed reaches a session once it reconnects (`/mcp`); a changed description,
schema or instructions only a new conversation.

The server sends its own instructions, so a session needs no `CLAUDE.md` entry
to use it. They hold the capture rule, when and how an agent adds an item, in
`internal/mcpserver/server.go`.

The module needs Go 1.27; an older `go` downloads that toolchain on its own.
