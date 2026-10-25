## MODIFIED Requirements

### Requirement: Patching from the version read
`PATCH /api/issues/{id}` and `PATCH /api/people/{id}` SHALL accept optional `if_revision`, a JSON integer from 1 through 9007199254740991, passed exactly to the store. Null, strings, booleans, fractions, zero, negative and out-of-range values SHALL be refused as invalid naming `if_revision`. An issue revision mismatch SHALL answer status 409 with code `issue_stale`, and a person mismatch with code `person_stale`, each with field `if_revision`. The HTTP client SHALL send the expected revision whenever supplied, preserve omission otherwise, and decode returned revisions without losing precision. Legacy `if_updated_at` SHALL be rejected as an unsupported field, even if `if_revision` is also supplied.

#### Scenario: Stale patch
- **WHEN** an issue is patched with a different revision from the stored one
- **THEN** the response is status 409 with code `issue_stale` and field `if_revision`

#### Scenario: Stale person patch
- **WHEN** a person is patched with a different revision from the stored one
- **THEN** the response is status 409 with code `person_stale` and field `if_revision`

#### Scenario: Invalid revision on the wire
- **WHEN** either patch route receives a non-integer, null, nonpositive or out-of-range `if_revision`
- **THEN** it returns status 400 with code `invalid` and field `if_revision`

#### Scenario: Read time that is not a time
- **WHEN** an issue is patched with `{"if_updated_at":"yesterday"}`
- **THEN** the response is status 400 with code `invalid` and field `if_updated_at` because the legacy field is unsupported

#### Scenario: Legacy precondition rejected
- **WHEN** either patch route receives `if_updated_at`
- **THEN** it returns status 400 with code `invalid` naming `if_updated_at`, without writing

## ADDED Requirements

### Requirement: Revision in record responses
Full issue and person JSON objects SHALL contain numeric `revision` in get, list and mutation responses, including nested full records. Lightweight references SHALL retain their existing shape.

#### Scenario: Read and write revisions round trip
- **WHEN** the HTTP client reads an issue or person and submits a patch with that record's revision
- **THEN** it transmits that exact revision and returns the response's revision in the store model
