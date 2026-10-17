# worker Specification

## Purpose

The Cloudflare Worker the app is moving to: one Durable Object holding everything in SQLite, the store's rules ported from the Go version and where they differ, and the HTTP API in front of them.

## Requirements

### Requirement: One workspace per deployment
A deployment SHALL keep everything, its issues, projects, labels, comments and history, in one Durable Object reached by a fixed name, so every request, from any route or device, reads and writes the same database. No request SHALL reach a second instance.

#### Scenario: Two requests see the same database
- **WHEN** an issue is added by one request and read by another
- **THEN** the second request reads it from the same Durable Object instance and its one database

### Requirement: Schema migrations
The Durable Object SHALL apply its schema migrations, in order, before it serves its first request after starting. Each migration SHALL run once, inside a transaction that also records the new schema version, so a failed migration leaves the database at the previous version. A database whose recorded version is newer than the Worker knows SHALL be refused, and every request SHALL fail with an internal error until a Worker that knows it is deployed.

#### Scenario: New database
- **WHEN** the Durable Object starts with an empty database
- **THEN** every migration is applied, the recorded schema version is the latest, and the projects, issues, labels, issue labels, links, comments, relations, changesets and changes tables exist

#### Scenario: Restart
- **WHEN** the Durable Object starts again with a database at the latest version
- **THEN** no migration runs

#### Scenario: Failed migration
- **WHEN** a migration fails partway
- **THEN** none of its statements remain and the recorded schema version is unchanged

#### Scenario: Newer database
- **WHEN** the recorded schema version is higher than the latest migration
- **THEN** a request to the health endpoint fails with status 500 and code `internal`

### Requirement: Health endpoint
`GET /healthz` SHALL answer status 200 with a JSON object holding `ok` set to `true` and the database's schema version, only after reading the version from the Durable Object's database. If the Durable Object or its database fails, it SHALL answer status 500 with the error shape.

#### Scenario: Healthy
- **WHEN** `GET /healthz` is requested and the database is at schema version 1
- **THEN** the response is status 200 with body `{"ok":true,"schema_version":1}`

### Requirement: Error shape
Every error response SHALL have a JSON body `{"error":{"code":...,"message":...}}`, using the codes the command line already uses: `not_found` with status 404, `invalid` with 400, `conflict` with 409 and `internal` with 500. An `invalid` error about one field SHALL name it in `field`. A known path asked with a method it does not take SHALL answer status 405 with code `invalid`. An internal error's message SHALL NOT include its cause; the cause SHALL be logged instead.

#### Scenario: Unknown path
- **WHEN** `GET /nowhere` is requested
- **THEN** the response is status 404 with code `not_found` and a message naming the path

#### Scenario: Field at fault
- **WHEN** `POST /api/issues` is sent with the title `" "`
- **THEN** the response is status 400 with code `invalid`, field `title` and the message `Title is required.`

#### Scenario: Wrong method
- **WHEN** `POST /healthz` or `PUT /api/issues/1` is requested
- **THEN** the response is status 405 with code `invalid`

#### Scenario: Internal failure
- **WHEN** a request fails with an unexpected error
- **THEN** the response is status 500 with code `internal`, its message does not contain the error's text, and the error is logged

### Requirement: Ported writes
The Worker SHALL add and update issues, add comments, add and remove labels, and add projects as `todo-store`, `labels`, `projects` and `history` require, including their text and date rules, and SHALL record each write's history in the same transaction, with its entry point and reason when given, so both are stored or neither is. A write that changes nothing SHALL write nothing. Where those specs differ from the Worker, the requirements below apply. Deleting, restoring and purging, links and relations are not yet ported.

#### Scenario: Sub-issue takes its parent's project
- **WHEN** an issue is added under a parent that belongs to a project, naming no project of its own
- **THEN** it belongs to the parent's project, and naming no project with null leaves it in none

#### Scenario: Update that changes nothing
- **WHEN** an issue is updated with the values it already has
- **THEN** its updated time stays the same and no changeset is recorded

#### Scenario: Label added twice
- **WHEN** a label is added to an issue that already has it in another case
- **THEN** the issue keeps one label in its first spelling and only the first add is recorded

#### Scenario: Rejected write
- **WHEN** a write is rejected, such as a comment that is only invisible characters
- **THEN** nothing it would have changed is stored and no changeset is recorded

### Requirement: Case ignored for ASCII letters
Where `list-query`, `todo-store`, `projects` and `labels` say case is ignored for letters of any script, in unique names, in search, in the `person` and `labels` filters and in the `title` and `name` sorts, the Worker SHALL ignore case for ASCII letters only. Other letters SHALL compare as written.

#### Scenario: Name in another case
- **WHEN** a project named `Launch` exists and a project named `launch` is added
- **THEN** it is rejected as a conflict on `name`

#### Scenario: Letters outside ASCII
- **WHEN** a project named `Équipe` exists and a project named `équipe` is added
- **THEN** both are kept, as different names

#### Scenario: Search ignoring case
- **WHEN** issues are listed with the search `PLAN`
- **THEN** an issue titled `Write the plan` is returned

#### Scenario: Label filter ignoring case
- **WHEN** issues are listed with `labels` `isAny` `review`
- **THEN** an issue labelled `Review` is returned

### Requirement: HTTP API
The Worker SHALL serve `POST /api/issues`, `GET` and `PATCH /api/issues/:id`, `POST /api/issues/:id/comments`, `PUT` and `DELETE /api/issues/:id/labels/:name`, `GET /api/issues/:id/history`, and `POST /api/projects`, besides the lists below. Request and response bodies SHALL be JSON using the command line's snake_case field names. Nullable response fields SHALL use null when absent; empty notes and source SHALL use empty strings, and unset priority SHALL use `none`. In an issue patch, null SHALL clear `notes`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until` and `project_id`; it SHALL NOT clear required `title` or `status`. Omitted fields SHALL stay unchanged. Request bodies SHALL reject unknown or unsupported fields as invalid, naming the field, before applying any changes. In particular, `source` and `parent_id` are accepted on issue creation but are not supported edits yet. Label writes SHALL accept an optional JSON object containing `reason`; an absent body SHALL remain valid, and a supplied malformed body or invalid reason SHALL be rejected. A field of the wrong JSON type SHALL be rejected as invalid, naming it. A path id SHALL be a whole number above 0 written in decimal digits; any other form, such as `0x10`, `1e1` or `01`, SHALL be rejected as invalid, naming `id`, never read as another id. `GET /api/issues/:id/history` SHALL take a view as the history list does, with `issue_id` `is` the issue added to its filters. A write SHALL answer with the record as it now reads, with status 201 when it created one, and SHALL record `api` as its entry point and the body's `reason`, if it has one.

#### Scenario: Adding an issue
- **WHEN** `POST /api/issues` is sent with `{"title":"  Write the plan ","priority":"high"}`
- **THEN** the response is status 201 with the issue titled `Write the plan`, status `open`, priority `high` and no labels

#### Scenario: Wrong JSON type
- **WHEN** `POST /api/issues` is sent with `project_id` as the string `"1"`
- **THEN** the response is status 400 with code `invalid` and field `project_id`

#### Scenario: Path id in another form
- **WHEN** issue 16 exists and `GET /api/issues/0x10` is requested
- **THEN** the response is status 400 with code `invalid` and field `id`

#### Scenario: Issue history through a view
- **WHEN** an issue has two changesets and `GET /api/issues/:id/history` is asked with the view `{"sort":{"field":"at","direction":"desc"},"perPage":1}`
- **THEN** the newer changeset is returned, with total 2 and 2 pages

#### Scenario: Entry point recorded
- **WHEN** an issue is patched over HTTP with `reason` `shipped`
- **THEN** its history holds a changeset with entry point `api` and reason `shipped`

#### Scenario: Clear notes and priority
- **WHEN** an issue with notes and high priority is patched with `{"notes":null,"priority":null}`
- **THEN** its notes are empty, its priority is `none`, omitted fields stay unchanged, and history records both cleared values

#### Scenario: Unsupported edit
- **WHEN** an issue is patched with a valid title change and unsupported `parent_id`
- **THEN** the response is status 400 with code `invalid` and field `parent_id`, and neither the issue nor its history changes

#### Scenario: Label reason
- **WHEN** a label is added or removed over HTTP with a JSON body holding `reason`
- **THEN** its changeset records that reason and entry point `api`

#### Scenario: Invalid label metadata
- **WHEN** a label write supplies malformed JSON or an invalid reason
- **THEN** the response is status 400 and labels and history remain unchanged

### Requirement: Lists take a view
The Worker SHALL list issues, projects and history through a view that follows `list-query` in full: its shape, operators, fixed fields, default filters, sorting, paging, page result and limits. Each list SHALL have the fields, operators, value types, sorts and defaults given for it in `todo-store`, `projects` and `history`, except where the requirements below differ. Over HTTP a view SHALL be the `view` query parameter holding JSON, and the JSON text SHALL be read strictly, so a repeated key or a key in another case is rejected as invalid, naming it. A list route SHALL refuse any other query parameter, and `view` given more than once, as invalid, naming it, rather than ignore it. Over RPC a view SHALL be an object; since a parsed object cannot show a repeated key, only its keys' case and its values' types are checked. Every list SHALL return `items`, `total`, `page`, `per_page`, `total_pages` and `view`, the view as applied.

#### Scenario: Two filters over HTTP
- **WHEN** `GET /api/issues` is asked with a view holding filters `status` `is` `waiting` and `priority` `is` `high`
- **THEN** only waiting issues of high priority are returned

#### Scenario: Repeated key over HTTP
- **WHEN** `GET /api/issues` is asked with the view `{"perPage":2,"perPage":3}`
- **THEN** the response is status 400 with code `invalid` and field `perPage`

#### Scenario: Other query parameter
- **WHEN** `GET /api/issues?status=done` is requested
- **THEN** the response is status 400 with code `invalid` and field `status`

#### Scenario: Key in another case over RPC
- **WHEN** issues are listed over RPC with the view object `{"PERPAGE":1}`
- **THEN** it is rejected as invalid, naming `PERPAGE`

#### Scenario: Defaults shown
- **WHEN** issues are listed with no view
- **THEN** the returned view holds the filters `status` `isAny` `open` and `waiting`, `snoozed` `is` false and `deleted` `is` false, and the sort `priority` `asc`

#### Scenario: History of one issue
- **WHEN** history is listed with the view filter `issue_id` `is` an issue's id
- **THEN** a page of that issue's changesets is returned, oldest first, counting changesets rather than changes

#### Scenario: Page too far to count
- **WHEN** 3 issues match and page 9223372036854775807 is asked for with `perPage` 2
- **THEN** no issues are returned, with total 3 and 2 pages

### Requirement: Days in the configured time zone
The `TIME_ZONE` setting SHALL name the IANA time zone whose days the Worker uses: a date compared with a stored time SHALL mean that whole day in the zone, and the date a snooze is judged by SHALL be today's date in the zone. With no setting the zone SHALL be UTC. A name the runtime does not know SHALL make every request fail with an internal error, its cause logged, until the setting is fixed.

#### Scenario: Closed on a day in the zone
- **WHEN** `TIME_ZONE` is `America/Chicago`, an issue was closed at `2026-10-15T03:00:00Z`, and issues are listed with `closed_at` `on` `2026-10-14` and every status
- **THEN** the issue is returned, since it closed at 22:00 on 14 October in Chicago

#### Scenario: Snooze ends on the zone's date
- **WHEN** `TIME_ZONE` is `America/Chicago`, an issue is snoozed until `2026-10-15`, and issues are listed at `2026-10-15T03:00:00Z`
- **THEN** the issue is left out, since it is still 14 October in Chicago

#### Scenario: No setting
- **WHEN** `TIME_ZONE` is not set and issues are listed with `closed_at` `on` `2026-10-14`
- **THEN** the day runs from `2026-10-14T00:00:00Z` to `2026-10-15T00:00:00Z`

#### Scenario: Unknown zone
- **WHEN** `TIME_ZONE` is `Mars/Olympus_Mons`
- **THEN** `GET /healthz` fails with status 500 and code `internal`

### Requirement: Issue fields not yet available
The issue list SHALL NOT offer the `link` and `blocked` fields until the changes that port links and relations add them. A filter on either SHALL be rejected like a filter on any field the list does not define.

#### Scenario: Link filter
- **WHEN** issues are listed with the filter `link` `is` `acme/repo#12`
- **THEN** it is rejected as invalid, naming the first filter and `link`

### Requirement: RPC inputs
Each Workspace RPC method SHALL check its arguments on arrival, as the HTTP API checks request bodies: an argument or field of the wrong JSON type, and a key the method does not take, SHALL be rejected as invalid, naming the field in snake_case as the domain's own errors do, before anything changes.

#### Scenario: Wrong type over RPC
- **WHEN** an issue is added over RPC with `{"title":"x","waitingOn":3}`
- **THEN** it is rejected as invalid, naming `waiting_on`, and no issue is stored

#### Scenario: Unknown key over RPC
- **WHEN** an issue is patched over RPC with `{"source":"y"}`
- **THEN** it is rejected as invalid, naming `source`, and the issue is unchanged
