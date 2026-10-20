## Context

See proposal.md for why, and the specs for the behaviour. The store has the `People` interface, kept out of `store.Service` only until the HTTP client could implement it; `TestServiceHasEveryOperation` skips its methods until then. Projects are the model at every layer: `internal/cli/projects.go` holds the `project` commands, their JSON form and rows, with `projectID` reading an id or a name and `projectLister` driving `listPage`; `internal/httpapi/projects.go` holds the routes, `decode.go` the bodies, `json.go` the JSON form, and `client.go` the client methods. A history change's JSON already carries `person_id`.

## Goals / Non-Goals

**Goals:**
- People reachable everywhere a project is, through the same layers and the same shapes.

**Non-Goals:**
- MCP tools for people; that is `add-people-mcp`.
- Showing what waits on a person or is owed to them; issues point at people in `link-issues-to-people`.
- Naming a person by an identity on the command line. `person list --github` finds someone by one; how a typed name or identity resolves to a person everywhere is decided in `link-issues-to-people`.

## Decisions

### `People` joins `Service`

`Service` embeds `People`, `httpapi.Client` implements it, and the exemption in `TestServiceHasEveryOperation` goes. `TestServicesAgree` gains people steps, a refusal with a person code among them, so the client is proven to read every person field and code back as the store gives it.

### A file per kind, shaped like projects

`internal/cli/people.go` and `internal/httpapi/people.go` follow their project files: `personOut` for `--json`, rows of id, name and identities, a detail view adding the notes, `personID` reading an id or a name, and `personLister` for `listPage`. The commands and listers stay separate from the project ones, near-identical as they are, as the store keeps its listers and writes.

### Identity filter flags

`person list` adds `--email`, `--github`, `--linear-id` and `--slack-id` as `is` filters on the view's identity fields, so the store reads each as it reads a written value (`@SamLee` finds `samlee`). An error about one names its flag, as `--status` does for projects.

### Bodies and clearing

`newPersonBody` takes `name` and the five optional strings; `personPatchBody` takes each as an optional value where null clears, except `name`, which null refuses, as a project's `name`. The command line passes an empty `--email ""` on as an empty value, which the store clears, as `project edit --target ""` does.

## Risks / Trade-offs

- [Two people commands named nearly like the issue verbs, `person rm` beside `rm`] → They follow `project rm`, `restore` and `purge`, which already sit beside the issue verbs.

## Tests

Following `docs/testing.md`, each layer tests only what it adds; the store's rules are tested in the store already:

- `internal/cli`: a new `people_test.go` with the `People` and `Naming a person` scenarios (flags, text and JSON output, the identity filter, clearing, notes from standard input, purge without `--yes`, paging) and `Person as JSON`. They run against a server as well in `make check`.
- `internal/httpapi`: `TestPeopleRoutes` in a new `people_test.go`, as `TestProjectRoutes` covers projects, with `Adding a person`, `Clearing a person's identity` and `GET /api/people` refusing another query parameter; the person JSON in `TestRecordsSurviveTheirJSON`.
- `internal/store`: people steps in `TestServicesAgree`, and `TestServiceHasEveryOperation` with no exemption.
