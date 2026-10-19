## MODIFIED Requirements

### Requirement: Commands
`todos` SHALL offer these commands. Issues use flat verbs: `add`, `list`, `show`, `edit`, `done`, `drop`, `reopen`, `wait`, `comment`, `label`, `unlabel`, `labels`, `relate`, `unrelate`, `link`, `unlink`, `rm`, `restore` and `purge`. Projects sit under `project`: `project add`, `project list`, `project show`, `project edit`, `project rm`, `project restore` and `project purge`. `serve` runs the HTTP API that `http-api` describes. `todos --help` and `todos <command> --help` SHALL describe the commands and their flags. `todos --version` SHALL print the version.

#### Scenario: Help
- **WHEN** `todos --help` is run
- **THEN** it lists every command and exits 0

#### Scenario: Unknown command
- **WHEN** `todos finish 4` is run
- **THEN** it prints a usage error naming `finish` and exits 2

### Requirement: Database and entry point
Every command SHALL use the database named by `TODOS_DB`, or the default location when it is unset. When `TODOS_SERVER` names a server's address, every command but `serve` SHALL instead send its operations to that server, with the same results, output and exit codes, and SHALL NOT open a database file. A `TODOS_SERVER` that is not an `http` or `https` address, or is `http` with a host that is not a loopback address, SHALL be refused before anything is sent. Every write SHALL record `cli` as its entry point, against a server too. A write command given `--reason` SHALL record that reason with the write, and an invalid reason SHALL be rejected once, before any write. Help, `help <command>`, `<command> --help` and `--version` SHALL NOT open or create the database, its directory or the log file, or contact a server.

#### Scenario: Reason recorded
- **WHEN** `todos drop 4 --reason "superseded by ABC-9"` is run
- **THEN** issue 4's history shows the change with entry point `cli` and reason `superseded by ABC-9`

#### Scenario: Version without a database
- **WHEN** `todos --version` is run with `TODOS_DB` naming a file that does not exist
- **THEN** it prints the version and the file is not created

#### Scenario: Help creates nothing
- **WHEN** `todos add --help` is run with `TODOS_DB` naming a file in a directory that does not exist
- **THEN** it prints the help, and neither the directory nor a log file is created

#### Scenario: Bad reason over several ids
- **WHEN** `todos done 4 5 --reason` is given a reason holding a line break
- **THEN** it prints one error about the reason, changes neither issue, and exits 1

#### Scenario: Plain HTTP to another machine
- **WHEN** a command is run with `TODOS_SERVER` set to `http://example.com:8090`
- **THEN** it prints an error saying the server must be `https` unless it is on this machine, sends nothing, and exits 1

#### Scenario: Command against a server
- **WHEN** `todos add "Reply on ABC-123"` is run with `TODOS_SERVER` naming a running server
- **THEN** the server stores the issue with entry point `cli`, the command prints it as it would locally, and no database file is opened

### Requirement: Errors and exit codes
A command SHALL exit 0 on success, 1 when the store rejects or fails an operation, and 2 on a usage error (an unknown command or flag, missing or extra arguments, an id that is not a positive whole number). Asking for help on an unknown command, as `todos help <name>` or `todos <name> --help`, SHALL be a usage error naming it. A rejected operation SHALL print the store's message on standard error. An internal error SHALL print the generic message and the path of the log file holding the detail, and SHALL NOT print the detail. An internal error on the server named by `TODOS_SERVER` SHALL say instead that the detail is in the server's log. A server that cannot be reached SHALL be an internal error whose detail is in the local log. An error caused by a flag or argument SHALL name it as the user typed it, such as `--per-page` rather than `perPage`, and SHALL state the rule broken in plain words. No message SHALL show the text of a parser or library error, a Go type or field name, or a bare `EOF`.

#### Scenario: Rejected write
- **WHEN** `todos edit 4 --priority critical` is run
- **THEN** it prints the store's message about priority on standard error and exits 1

#### Scenario: Internal failure
- **WHEN** a command fails because the database cannot be read
- **THEN** it prints `Something went wrong.` and the log file's path, without the cause, and exits 1

#### Scenario: Internal failure on the server
- **WHEN** a command against a server fails because the server's database cannot be read
- **THEN** it prints `Something went wrong.` and says the detail is in the server's log, and exits 1

#### Scenario: Server not reachable
- **WHEN** a command is run with `TODOS_SERVER` naming an address where nothing answers
- **THEN** it prints `Something went wrong.` and the local log file's path, and exits 1

#### Scenario: Id not a number
- **WHEN** `todos done four` is run
- **THEN** it prints a usage error and exits 2

#### Scenario: Help for an unknown command
- **WHEN** `todos help finish` or `todos finish --help` is run
- **THEN** it prints a usage error naming `finish` and exits 2

#### Scenario: Bad number in a flag
- **WHEN** `todos list --per-page x` is run
- **THEN** it prints a usage error saying `--per-page` must be a whole number, without `strconv`, and exits 2

#### Scenario: Empty view
- **WHEN** `todos list --view ''` is run
- **THEN** it prints an error saying the view is empty, without `EOF`

#### Scenario: Page size from a flag
- **WHEN** `todos list --per-page -1` is run
- **THEN** the error names `--per-page`, not `perPage`
