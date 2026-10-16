## MODIFIED Requirements

### Requirement: Database and entry point
Every command SHALL use the database named by `TODOS_DB`, or the default location when it is unset. Every write SHALL record `cli` as its entry point. A write command given `--reason` SHALL record that reason with the write, and an invalid reason SHALL be rejected once, before any write. Help, `help <command>`, `<command> --help` and `--version` SHALL NOT open or create the database, its directory or the log file.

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

### Requirement: Projects
`todos project add <name>` SHALL create a project, with `--description`, `--status` and `--target` (a date). `todos project list` SHALL list projects using the store's defaults: `active` and `paused`, not deleted, in the store's order, every match on one page, each with its open and closed issue counts. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status), `--deleted` (only deleted projects) and `--text` (the search). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. When the page holds fewer projects than matched, the text output SHALL end with the page, the number of pages and the total. `todos project show <project>` SHALL print the project and every open and waiting issue in it, snoozed ones included and shown as snoozed, so the issues listed agree with the counts shown. `todos project edit <project>` SHALL change only the fields whose flags are given: `--name`, `--description`, `--status` and `--target`. `todos project rm`, `restore` and `purge` SHALL delete, restore and purge a project, `purge` needing `--yes`. Wherever a project is named, by these commands or by `--project` on issues, it SHALL be accepted as an id or as a name ignoring case.

#### Scenario: Project by name
- **WHEN** `todos add "Draft plan" --project billing` is run and project `Billing` exists
- **THEN** the issue is added to `Billing`

#### Scenario: Unknown project name
- **WHEN** `todos project show Nope` is run and no project has that name
- **THEN** it prints that the project does not exist and exits 1

#### Scenario: Sorted and paged projects
- **WHEN** 5 projects are active and `todos project list --sort name --desc --per-page 2` is run
- **THEN** the first two projects by name from Z to A are printed, followed by `Page 1 of 3, 5 projects.`

#### Scenario: Project view and flags together
- **WHEN** `todos project list --view '{"search":"billing"}' --all` is run
- **THEN** it prints a usage error and exits 2

#### Scenario: Bad sort flag
- **WHEN** `todos project list --sort priority` is run
- **THEN** it prints that the list cannot be sorted by `priority`, with `--json` naming the field `sort`, and exits 1

#### Scenario: Snoozed issues in a project
- **WHEN** project `Billing` has one open issue and one open issue snoozed until next month, and `todos project show billing` is run
- **THEN** both issues are listed, the second marked as snoozed

### Requirement: JSON output
Every command given `--json` SHALL print one JSON value on standard output instead of text: an issue or project list as an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`, a label list as an array, the links printed by `link` and `unlink` as an array, a single issue or project as an object, and for a command over several ids an array of the changed issues. A link SHALL carry `id`, `kind`, `ref` and `url`, and its cached title, state and checked time when set. Field names SHALL be snake_case, unset optional fields SHALL be omitted, dates SHALL be `YYYY-MM-DD` and times RFC 3339 in UTC. `--json` SHALL take effect wherever it appears among the arguments before a `--`, including after a flag that is in error. With `--json`, a failed command SHALL print exactly one object to standard error: `error`, holding `code`, `message` and, for invalid input, `field`. A command over several ids, labels or links that fails on more than one SHALL describe the first failure in `error` and add `errors`, an array holding every failure in order, each with `code`, `message`, `field` when set, and `target`, the id, label or link it concerns as given.

#### Scenario: List as JSON
- **WHEN** `todos list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are issues, each with `id`, `title` and `status`

#### Scenario: Project list as JSON
- **WHEN** `todos project list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are projects, each with `id`, `name` and `status`, and whose `view` holds the default filters and sort

#### Scenario: Links as JSON
- **WHEN** `todos link 4 https://github.com/acme/repo/pull/12 --json` is run
- **THEN** standard output parses as a JSON array of issue 4's links, one with `kind` `github_pr`, `ref` `acme/repo#12` and that URL

#### Scenario: Error as JSON
- **WHEN** `todos show 99 --json` is run and there is no issue 99
- **THEN** standard error holds `{"error":{"code":"not_found","message":"Issue 99 does not exist."}}` and it exits 1

#### Scenario: Flag error before --json
- **WHEN** `todos list --bogus --json` is run
- **THEN** standard error holds one JSON object with code `usage` naming `--bogus`, and it exits 2

#### Scenario: Several failures as JSON
- **WHEN** `todos done 98 99 --json` is run and neither issue exists
- **THEN** standard output holds `[]`, standard error holds one JSON object whose `error` is the failure for 98 and whose `errors` lists the failures for `98` and `99`, and it exits 1

### Requirement: Errors and exit codes
A command SHALL exit 0 on success, 1 when the store rejects or fails an operation, and 2 on a usage error (an unknown command or flag, missing or extra arguments, an id that is not a positive whole number). Asking for help on an unknown command, as `todos help <name>` or `todos <name> --help`, SHALL be a usage error naming it. A rejected operation SHALL print the store's message on standard error. An internal error SHALL print the generic message and the path of the log file holding the detail, and SHALL NOT print the detail. An error caused by a flag or argument SHALL name it as the user typed it, such as `--per-page` rather than `perPage`, and SHALL state the rule broken in plain words. No message SHALL show the text of a parser or library error, a Go type or field name, or a bare `EOF`.

#### Scenario: Rejected write
- **WHEN** `todos edit 4 --priority critical` is run
- **THEN** it prints the store's message about priority on standard error and exits 1

#### Scenario: Internal failure
- **WHEN** a command fails because the database cannot be read
- **THEN** it prints `Something went wrong.` and the log file's path, without the cause, and exits 1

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

### Requirement: Command log
Each command SHALL be logged once when it finishes, with the command's name, its exit code and its duration, and without its arguments or flag values. Help, `help <command>`, `<command> --help` and `--version` SHALL NOT be logged.

#### Scenario: Logged command
- **WHEN** `todos add "Reply on ABC-123"` is run
- **THEN** the log holds an entry for command `add` with exit code 0, and no line contains `Reply on ABC-123`

#### Scenario: Help not logged
- **WHEN** `todos --version` is run
- **THEN** the log gains no entry
