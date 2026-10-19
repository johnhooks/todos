## ADDED Requirements

### Requirement: Patching from the version read
`PATCH /api/issues/{id}` SHALL also take `if_updated_at`, an RFC 3339 time with an offset, passed to the store as the updated timestamp the caller read. A value that is not such a time, and null, SHALL be refused as invalid, naming `if_updated_at`. An issue changed since SHALL answer status 409 with code `conflict` and field `if_updated_at`. The HTTP client SHALL send the read time whenever its caller gives one.

#### Scenario: Stale patch
- **WHEN** an issue is patched with an `if_updated_at` earlier than its updated time
- **THEN** the response is status 409 with code `conflict` and field `if_updated_at`, and neither the issue nor its history changes

#### Scenario: Read time that is not a time
- **WHEN** an issue is patched with `{"if_updated_at":"yesterday"}`
- **THEN** the response is status 400 with code `invalid` and field `if_updated_at`
