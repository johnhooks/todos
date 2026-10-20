## Why

People exist in the store, but only the store can reach them: no command, route or client does. The owner needs to add, find and correct people from the command line, and every command has to work against a server as well as a local file, so people need the HTTP API and its client too. This is the second of the four people changes; MCP tools and pointing issues at people follow.

## What Changes

- `todos person` commands, beside `todos project`: `person add <name>`, `person list`, `person show <person>`, `person edit <person>`, `person rm`, `person restore` and `person purge` (with `--yes`).
- `person add` and `person edit` take `--email`, `--github`, `--linear-id`, `--slack-id` and `--notes` (`-` reads notes from standard input); `edit` also takes `--name`, and an empty value clears an identity or the notes.
- `person list` lists live people by name, a page at a time, with `--deleted`, `--text`, and `--email`, `--github`, `--linear-id` and `--slack-id` to find someone by an identity as written, plus the sort, page and `--view` flags `project list` takes.
- A person is named on the command line by id or by name ignoring case, deleted people included, as a project is.
- `--json` prints a person, or a page of people, with snake_case fields.
- HTTP routes: `GET` and `POST /api/people`, `GET`, `PATCH` and `DELETE /api/people/{id}`, `POST /api/people/{id}/restore` and `/purge`, and `GET /api/people/named/{name}`, with bodies using the command line's names and `null` clearing an identity or the notes in a patch.
- The HTTP client implements people, so `People` joins `store.Service` and the command line works on people against a server.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli`: the `person` commands, naming a person, and people in `--json` output.
- `http-api`: the people routes, their request bodies, their responses, and `GET /api/people` taking a view.

## Impact

- `internal/cli`: a new `people.go` with the `person` commands and their output; the command list.
- `internal/httpapi`: a new `people.go` with the routes; person bodies in `decode.go`; the person JSON; the client's people methods.
- `internal/store`: `People` joins `Service`, so the HTTP client must implement it; the service contract test covers people.
- `README.md`: the person commands and routes.
- No change to the store's rules, MCP or issues; no new dependency.
