## MODIFIED Requirements

### Requirement: Patching from the version read
`PATCH /api/issues/{id}` and `PATCH /api/people/{id}` SHALL also take `if_updated_at`, an RFC 3339 time with an offset, passed to the store as the updated timestamp the caller read. A value that is not such a time, and null, SHALL be refused as invalid, naming `if_updated_at`. An issue changed since SHALL answer status 409 with code `issue_stale`, and a person changed since with code `person_stale`, each with field `if_updated_at`. The HTTP client SHALL send the read time whenever its caller gives one.

#### Scenario: Stale patch
- **WHEN** an issue is patched with an `if_updated_at` earlier than its updated time
- **THEN** the response is status 409 with code `issue_stale` and field `if_updated_at`, and neither the issue nor its history changes

#### Scenario: Stale person patch
- **WHEN** a person is patched with an `if_updated_at` earlier than their updated time
- **THEN** the response is status 409 with code `person_stale` and field `if_updated_at`, and neither the person nor their history changes

#### Scenario: Read time that is not a time
- **WHEN** an issue is patched with `{"if_updated_at":"yesterday"}`
- **THEN** the response is status 400 with code `invalid` and field `if_updated_at`
