## ADDED Requirements

### Requirement: One list per deployment
A deployment SHALL keep the whole list in one Durable Object, reached by a fixed name, so every request, from any route or device, reads and writes the same database. No request SHALL reach a second instance.

#### Scenario: Two requests see the same database
- **WHEN** two requests arrive through different routes
- **THEN** both are served by the same Durable Object instance and its one database

### Requirement: Schema migrations
The Durable Object SHALL apply its schema migrations, in order, before it serves its first request after starting. Each migration SHALL run once, inside a transaction that also records the new schema version, so a failed migration leaves the database at the previous version. A database whose recorded version is newer than the Worker knows SHALL be refused, and every request SHALL fail with an internal error until a Worker that knows it is deployed.

#### Scenario: New database
- **WHEN** the Durable Object starts with an empty database
- **THEN** every migration is applied and the recorded schema version is the latest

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
Every error response SHALL have a JSON body `{"error":{"code":...,"message":...}}`, using the codes the command line already uses: `not_found`, `invalid`, `conflict` and `internal`. An internal error's message SHALL NOT include its cause; the cause SHALL be logged instead.

#### Scenario: Unknown path
- **WHEN** `GET /nowhere` is requested
- **THEN** the response is status 404 with code `not_found` and a message naming the path

#### Scenario: Wrong method
- **WHEN** `POST /healthz` is requested
- **THEN** the response is status 405 with code `invalid`

#### Scenario: Internal failure
- **WHEN** a request fails with an unexpected error
- **THEN** the response is status 500 with code `internal`, its message does not contain the error's text, and the error is logged
