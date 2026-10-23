## MODIFIED Requirements

### Requirement: Routes
The server SHALL offer every operation of the store, each running that operation so its rules and messages apply unchanged:
- issues: `GET` and `POST /api/issues`, `GET`, `PATCH` and `DELETE /api/issues/{id}`, `POST /api/issues/{id}/restore` and `/purge`, and `GET /api/issues/{id}/history`;
- comments: `POST /api/issues/{id}/comments` with `body`, `DELETE /api/comments/{id}`, and `POST /api/comments/{id}/restore` and `/purge`;
- labels: `PUT` and `DELETE /api/issues/{id}/labels/{name}`, and `GET /api/labels`;
- links: `POST /api/issues/{id}/links` with `url`, and `DELETE /api/issues/{id}/links` with `link`, a URL, path or ref;
- relations: `POST /api/issues/{id}/relations` with `kind`, one of `blocks`, `blocked_by`, `related` or `duplicate_of`, and `issue_id`, and `DELETE /api/issues/{id}/relations/{other}`;
- projects: `GET` and `POST /api/projects`, `GET`, `PATCH` and `DELETE /api/projects/{id}`, `POST /api/projects/{id}/restore` and `/purge`, and `GET /api/projects/named/{name}`, finding a project by name as the store does;
- people: `GET` and `POST /api/people`, `GET`, `PATCH` and `DELETE /api/people/{id}`, `POST /api/people/{id}/restore` and `/purge`, and `GET /api/people/named/{name}`, finding a person by name as the store does;
- history: `GET /api/history`.

A path under `/api/`, or `/healthz`, that the server does not have SHALL answer status 404 with code `not_found`, and such a path it has, asked with a method it does not take, status 405 with code `method_not_allowed` and an `Allow` header naming the methods it takes. Every other path SHALL belong to the pages, which answer it as `web` describes.

#### Scenario: Unknown path
- **WHEN** `GET /api/nowhere` is requested
- **THEN** the response is status 404 with code `not_found` and a message naming the path

#### Scenario: Wrong method
- **WHEN** `PUT /api/issues/1` or `POST /healthz` is requested
- **THEN** the response is status 405 with code `method_not_allowed`, and `POST /api/labels` names `GET, HEAD` in its `Allow` header

#### Scenario: Path outside the API
- **WHEN** `GET /nowhere` is requested
- **THEN** the pages answer it, not the JSON error shape

#### Scenario: Store rules apply
- **WHEN** `POST /api/issues` is sent with the title `" "`
- **THEN** the response is status 400 with code `invalid`, field `title` and the store's message `Title is required.`

#### Scenario: Label name with a slash
- **WHEN** `PUT /api/issues/4/labels/team%2Fbackend` is requested
- **THEN** issue 4 gains the label `team/backend`

### Requirement: Error shape
Every error response other than a page's, which `web` describes, SHALL have a JSON body `{"error":{"code":...,"message":...}}` whose code is one of those `errors` defines. The status SHALL follow the code's kind, so each code always answers with one status: `invalid` 400; `not_found` and every domain code of kind `not_found` 404; every domain code of kind `deleted`, `not_deleted`, `exists`, `stale`, `cycle` or `chain` 409; `forbidden` 403; `method_not_allowed` 405; `too_large` 413; and `internal` 500. An error about one input SHALL name it in `field`. An error about one filter of a view SHALL also give `filter`, holding the filter's `index` from 0 and the `detail` without its place, so a client that built the view from its own inputs can name the input instead. An internal error's message SHALL NOT include its cause; the cause SHALL be logged.

#### Scenario: Error about a filter
- **WHEN** `GET /api/issues` is asked with a view whose second filter is `priority` `is` `critical`
- **THEN** the response is status 400 with field `filters[1]`, a message starting `Filter 2:`, and `filter` holding index 1 and the detail alone

#### Scenario: Missing record and missing path
- **WHEN** `GET /api/issues/99` is requested and no issue 99 exists, and `GET /api/nothing` is requested
- **THEN** both responses are status 404, the first with code `issue_not_found` and the second with code `not_found`

#### Scenario: Deleted record
- **WHEN** a comment is posted to deleted issue 4
- **THEN** the response is status 409 with code `issue_deleted`

#### Scenario: Internal failure
- **WHEN** a request fails with an unexpected error
- **THEN** the response is status 500 with code `internal`, its message does not contain the error's text, and the error is logged

### Requirement: Request log
Each request SHALL be logged once when it finishes, in the log beside the database, with its method, the route it matched, its status and its duration. For a page, the route SHALL be the page's own, such as `GET /today`. A request for a path no route or page has SHALL be logged with the route `unmatched`. The log SHALL NOT hold a request's body, its query parameters, or a name or title from its path.

#### Scenario: Logged request
- **WHEN** `GET /api/projects/named/Launch` is answered
- **THEN** the log holds one entry for route `GET /api/projects/named/{name}` with status 200, and no entry contains `Launch`

#### Scenario: Logged page
- **WHEN** `GET /today` is answered
- **THEN** the log holds one entry for route `GET /today` with status 200

#### Scenario: Logged miss
- **WHEN** `GET /api/nowhere` and `GET /nowhere` are answered
- **THEN** the log holds an entry for each with route `unmatched` and status 404
