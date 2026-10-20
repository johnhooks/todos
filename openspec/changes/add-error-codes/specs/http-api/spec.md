## MODIFIED Requirements

### Requirement: Error shape
Every error response SHALL have a JSON body `{"error":{"code":...,"message":...}}` whose code is one of those `errors` defines. The status SHALL follow the code's kind, so each code always answers with one status: `invalid` 400; `not_found` and every domain code of kind `not_found` 404; every domain code of kind `deleted`, `not_deleted`, `exists`, `stale`, `cycle` or `chain` 409; `forbidden` 403; `method_not_allowed` 405; `too_large` 413; and `internal` 500. An error about one input SHALL name it in `field`. An error about one filter of a view SHALL also give `filter`, holding the filter's `index` from 0 and the `detail` without its place, so a client that built the view from its own inputs can name the input instead. An internal error's message SHALL NOT include its cause; the cause SHALL be logged.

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

### Requirement: Patching from the version read
`PATCH /api/issues/{id}` SHALL also take `if_updated_at`, an RFC 3339 time with an offset, passed to the store as the updated timestamp the caller read. A value that is not such a time, and null, SHALL be refused as invalid, naming `if_updated_at`. An issue changed since SHALL answer status 409 with code `issue_stale` and field `if_updated_at`. The HTTP client SHALL send the read time whenever its caller gives one.

#### Scenario: Stale patch
- **WHEN** an issue is patched with an `if_updated_at` earlier than its updated time
- **THEN** the response is status 409 with code `issue_stale` and field `if_updated_at`, and neither the issue nor its history changes

#### Scenario: Read time that is not a time
- **WHEN** an issue is patched with `{"if_updated_at":"yesterday"}`
- **THEN** the response is status 400 with code `invalid` and field `if_updated_at`
