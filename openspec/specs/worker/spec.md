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
Where `projects` and `labels` say names are unique ignoring case for letters of any script, the Worker SHALL ignore case for ASCII letters only. Other letters SHALL compare as written.

#### Scenario: Name in another case
- **WHEN** a project named `Launch` exists and a project named `launch` is added
- **THEN** it is rejected as a conflict on `name`

#### Scenario: Letters outside ASCII
- **WHEN** a project named `Équipe` exists and a project named `équipe` is added
- **THEN** both are kept, as different names

### Requirement: HTTP API
The Worker SHALL serve `POST /api/issues`, `GET` and `PATCH /api/issues/:id`, `POST /api/issues/:id/comments`, `PUT` and `DELETE /api/issues/:id/labels/:name`, `GET /api/issues/:id/history`, and `POST /api/projects`, besides the lists below. Request and response bodies SHALL be JSON using the command line's snake_case field names. Nullable response fields SHALL use null when absent; empty notes and source SHALL use empty strings, and unset priority SHALL use `none`. In an issue patch, null SHALL clear `notes`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until` and `project_id`; it SHALL NOT clear required `title` or `status`. Omitted fields SHALL stay unchanged. Request bodies SHALL reject unknown or unsupported fields as invalid, naming the field, before applying any changes. In particular, `source` and `parent_id` are accepted on issue creation but are not supported edits yet. Label writes SHALL accept an optional JSON object containing `reason`; an absent body SHALL remain valid, and a supplied malformed body or invalid reason SHALL be rejected. A field of the wrong JSON type SHALL be rejected as invalid, naming it. A write SHALL answer with the record as it now reads, with status 201 when it created one, and SHALL record `api` as its entry point and the body's `reason`, if it has one.

#### Scenario: Adding an issue
- **WHEN** `POST /api/issues` is sent with `{"title":"  Write the plan ","priority":"high"}`
- **THEN** the response is status 201 with the issue titled `Write the plan`, status `open`, priority `high` and no labels

#### Scenario: Wrong JSON type
- **WHEN** `POST /api/issues` is sent with `project_id` as the string `"1"`
- **THEN** the response is status 400 with code `invalid` and field `project_id`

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

### Requirement: Listing stand-in
Until views are ported, `GET /api/issues` SHALL take `status` as a comma-separated list, `project_id`, `page` and `per_page`, and SHALL list live issues that are not snoozed, open and waiting unless `status` says otherwise, in the default issue order. `GET /api/projects` SHALL take `status`, `page` and `per_page`, and SHALL list live projects, active and paused unless `status` says otherwise. Both SHALL return `items`, `page`, `per_page`, `total` and `total_pages`, with `per_page` 0 meaning every match on one page.

#### Scenario: Closed issues left out
- **WHEN** an issue is closed and `GET /api/issues` is requested with no parameters
- **THEN** it is not listed, and `GET /api/issues?status=done` lists it

#### Scenario: Page offset exceeds safe integer range
- **WHEN** either list is requested with individually valid page and page-size numbers whose offset exceeds the safe integer range
- **THEN** it returns status 200 with an empty items array and the correct total and total pages, without sending the unsafe offset to SQLite
