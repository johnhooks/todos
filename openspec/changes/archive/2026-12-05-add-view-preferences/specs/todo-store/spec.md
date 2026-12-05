## ADDED Requirements

### Requirement: Preferences
The store SHALL keep preferences, each a key and a text value, in a table added by a schema upgrade that keeps every existing record. Reading a key that has no value SHALL answer that it has none, not an error. Writing a key SHALL replace its value, and writing an empty value SHALL remove the key. A key SHALL be at most 200 characters and a value at most 4000; a longer one SHALL be rejected as `invalid` naming `key` or `value`, changing nothing. Preferences SHALL record no history, advance no revision and change no issue, project, person or label, and SHALL NOT be offered through the HTTP API, MCP or the command line.

#### Scenario: Written and read
- **WHEN** `view:/backlog` is written as `priority=high` and then read
- **THEN** the read answers `priority=high`, and the history has no new entry

#### Scenario: Removed by an empty value
- **WHEN** `view:/backlog` has a value and is written as empty
- **THEN** a read answers that it has none

#### Scenario: Too long
- **WHEN** a value of 4001 characters is written
- **THEN** it is rejected as `invalid` naming `value`, and the key keeps its previous value

#### Scenario: Upgrade keeps the data
- **WHEN** a database from before this change is opened
- **THEN** it is upgraded with an empty preferences table and every issue, comment and history entry is as before
