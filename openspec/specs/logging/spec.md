# logging Specification

## Purpose

The log records what the application did, operation by operation, so a failure or surprising result can be traced afterwards from one file, whichever process caused it.

## Requirements

### Requirement: Log file location
The log SHALL be a file named `todos.log` in the same directory as the database file, whether that is the default location or one named by `TODOS_DB`. The file and any missing directories SHALL be created when the first entry is written, so a run that logs nothing creates nothing. The file SHALL be readable and writable by its owner only. Every process SHALL append to the same file.

#### Scenario: Default location
- **WHEN** the application starts with `TODOS_DB` unset
- **THEN** it logs to `~/.local/share/todos/todos.log`

#### Scenario: Database elsewhere
- **WHEN** `TODOS_DB` is `/tmp/scratch/todos.db`
- **THEN** it logs to `/tmp/scratch/todos.log`

#### Scenario: Nothing logged
- **WHEN** a run writes no log entry and the directory beside `TODOS_DB` does not exist
- **THEN** neither the directory nor `todos.log` is created

### Requirement: Log format
Each log entry SHALL be one line holding one JSON object with at least the time in UTC, the level and a message, plus the entry's attributes as fields.

#### Scenario: One entry
- **WHEN** an issue is added
- **THEN** one line is appended, and it parses as a JSON object with `time`, `level` and `msg`

### Requirement: Log level
`TODOS_LOG_LEVEL` SHALL set the lowest level written, one of `debug`, `info`, `warn` or `error`, ignoring case. Unset, it SHALL be `info`. An unknown value SHALL be treated as `info` and SHALL itself be logged as a warning naming the value.

#### Scenario: Debug enabled
- **WHEN** `TODOS_LOG_LEVEL` is `debug` and issues are listed
- **THEN** the read is logged

#### Scenario: Unknown level
- **WHEN** `TODOS_LOG_LEVEL` is `verbose`
- **THEN** the log level is `info` and a warning naming `verbose` is logged

### Requirement: Operations
Every store write SHALL be logged with its operation name, the ids of the records it concerns, its outcome and its duration. The outcome SHALL be `changed`, `unchanged`, or the error code. A rejected write (`invalid`, `not_found` or `conflict`) SHALL be logged at `info`. An `internal` error SHALL be logged once at `error`, with its cause and detail. A successful read SHALL be logged at `debug`; a read that fails with an internal error SHALL be logged at `error`.

#### Scenario: Successful write
- **WHEN** issue 4 is set to `done`
- **THEN** an `info` entry records operation `update_issue`, issue 4, outcome `changed` and the duration

#### Scenario: Rejected write
- **WHEN** a deleted issue is updated
- **THEN** an `info` entry records the operation, the issue and outcome `conflict`

#### Scenario: Internal failure
- **WHEN** a write fails because the database cannot be written
- **THEN** exactly one `error` entry records the operation, outcome `internal` and the cause

### Requirement: Startup
Opening the store SHALL log the database path and, for each schema upgrade applied, the version it moved from and to.

#### Scenario: Upgrade
- **WHEN** a version 2 database is opened by a version that knows 3
- **THEN** an entry records the path and an upgrade from 2 to 3

### Requirement: No content in the log
The log SHALL NOT contain titles, notes, comment text, people's names, label names, link URLs or any other value stored in a record. It SHALL identify records by id only.

#### Scenario: Title kept out
- **WHEN** an issue titled `Reply on ABC-123` is added
- **THEN** no log line contains `Reply on ABC-123`

### Requirement: Rotation
When the application starts and the log file is larger than 10 MB, the file SHALL be renamed to `todos.log.1`, replacing any earlier one, and a new `todos.log` SHALL be started.

#### Scenario: Large log
- **WHEN** the application starts and `todos.log` is 11 MB
- **THEN** that file becomes `todos.log.1` and `todos.log` is new

### Requirement: Logging never blocks work
A failure to open or write the log SHALL NOT fail any operation. If the log file cannot be opened, entries SHALL go to stderr instead, after one entry saying why.

#### Scenario: Unwritable directory
- **WHEN** the log file cannot be created
- **THEN** operations still succeed and log entries are written to stderr
