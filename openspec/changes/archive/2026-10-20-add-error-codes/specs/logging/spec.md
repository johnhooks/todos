## MODIFIED Requirements

### Requirement: Operations
Every store write SHALL be logged with its operation name, the ids of the records it concerns, its outcome and its duration. The outcome SHALL be `changed`, `unchanged`, or the error code. A rejected write, with any code but `internal`, SHALL be logged at `info`. An `internal` error SHALL be logged once at `error`, with its cause and detail. A successful read SHALL be logged at `debug`; a read that fails with an internal error SHALL be logged at `error`.

#### Scenario: Successful write
- **WHEN** issue 4 is set to `done`
- **THEN** an `info` entry records operation `update_issue`, issue 4, outcome `changed` and the duration

#### Scenario: Rejected write
- **WHEN** a deleted issue is updated
- **THEN** an `info` entry records the operation, the issue and outcome `issue_deleted`

#### Scenario: Internal failure
- **WHEN** a write fails because the database cannot be written
- **THEN** exactly one `error` entry records the operation, outcome `internal` and the cause
