# HTTP API

`todos serve` serves the database over a JSON HTTP API, on `127.0.0.1:8090`
unless `--addr` names another address. Until sign-in exists it listens only on
this machine and refuses any other address. An interrupt stops it after the
requests in flight finish. The same server serves the web pages and MCP at
`/mcp` ([mcp.md](mcp.md)).

The command line can use it in place of a database file: set `TODOS_SERVER`, for
example to `http://127.0.0.1:8090` ([cli.md](cli.md)).

## Conventions

The routes take and return JSON with the command line's snake_case names. Every
write takes an optional `reason`, kept in the issue's history, and `via` to name
where it came from (`api` by default). A purge answers 204. Errors carry a code
and, where it applies, the field at fault; [errors.md](errors.md) lists them.

## Routes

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

`GET /issues/{id}/context` serves an issue with its notes, links, relations and
comments as markdown, the text the pages' copy button puts on the clipboard.

## Views

A list takes a view in `?view=`, as JSON: filters, a sort and a page, in a shape
inspired by WordPress DataViews. The answer carries the page and the view as
applied, ready to pass back for the next page.

```json
{
  "search": "cutover",
  "filters": [
    { "field": "priority", "operator": "is_any", "value": ["urgent", "high"] },
    { "field": "status", "operator": "is_any", "value": ["open", "waiting"] }
  ],
  "sort": { "field": "due_on", "direction": "asc" },
  "page": 1,
  "per_page": 20
}
```

With no view, `/api/issues` returns the open, doing and waiting issues that are
not snoozed, most urgent first.

## Revisions

Issue and person records carry an integer `revision`. A `PATCH` may give
`if_revision`, the revision the caller read. The store compares it inside the
same SQLite write transaction as the edit. A mismatch returns 409 with code
`issue_stale` or `person_stale` and field `if_revision`, without changing data
or history. Reread the record and re-evaluate the edit before retrying.

Revisions advance for effective changes to the record and what it owns: an
issue's comments (added, edited, deleted, restored or purged), labels, links and
relations, and delete and restore. They do not version the whole linked graph. A
no-op keeps its revision; a compound change may advance it more than once.
Timestamps keep second precision.

## Private notes

A person's `private_notes` are for the owner alone. The API carries them; MCP
never does.
