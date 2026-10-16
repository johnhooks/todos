## MODIFIED Requirements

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
