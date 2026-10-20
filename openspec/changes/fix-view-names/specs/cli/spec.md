## MODIFIED Requirements

### Requirement: Listing issues
`todos list` SHALL list issues using the store's defaults: `open` and `waiting`, not snoozed, in the store's order, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status, snoozed included), `--text` (the search), `--due` (on or before), `--parent`, `--top`, `--project`, `--label` (repeatable, all required), `--person`, `--priority` (repeatable), `--link`, `--closed-since` (a date, from the start of that local day), `--snoozed` (include snoozed issues) and `--deleted` (only deleted issues). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. Each listed issue SHALL show its id, priority, status, title, and when set its due date, who it waits on, who it is owed to, its project, its labels and its sub-issue progress. When the page holds fewer issues than matched, the text output SHALL end with the page, the number of pages and the total. With `--json` the output SHALL be an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`.

#### Scenario: Default list
- **WHEN** `todos list` is run
- **THEN** open and waiting issues that are not snoozed are listed, and no others

#### Scenario: Waiting on a person
- **WHEN** `todos list --person qa` is run
- **THEN** issues waiting on `QA` or owed to `QA` are listed

#### Scenario: Done today
- **WHEN** `todos list --status done --closed-since today` is run
- **THEN** every issue set to `done` today is listed

#### Scenario: Everything live
- **WHEN** `todos list --all` is run
- **THEN** every issue that is not deleted is listed, snoozed or not, whatever its status

#### Scenario: One page
- **WHEN** 45 issues match and `todos list --per-page 20 --page 2` is run
- **THEN** 20 issues are listed, followed by `Page 2 of 3, 45 issues.`

#### Scenario: Recently closed first
- **WHEN** `todos list --all --sort closed_at --desc` is run
- **THEN** closed issues are listed most recently closed first, followed by issues never closed

#### Scenario: View from standard input
- **WHEN** `{"filters":[{"field":"priority","operator":"is_any","value":["urgent","high"]}]}` is piped to `todos list --view -`
- **THEN** open and waiting issues of urgent or high priority are listed

#### Scenario: View with flags
- **WHEN** `todos list --view - --status done` is run
- **THEN** it prints a usage error and exits 2

#### Scenario: Bad view
- **WHEN** `todos list --view '{"filters":[{"field":"assignee","operator":"is","value":"Sam"}]}'` is run
- **THEN** it prints an error naming `assignee` and exits 1

#### Scenario: Bad flag value
- **WHEN** `todos list --status closed` is run
- **THEN** it prints an error naming `--status` and the allowed statuses, and exits 1

#### Scenario: Empty list
- **WHEN** no issue matches
- **THEN** it prints that no issues match and exits 0

### Requirement: Errors and exit codes
A command SHALL exit 0 on success, 1 when the store rejects or fails an operation, and 2 on a usage error (an unknown command or flag, missing or extra arguments, an id that is not a positive whole number). Asking for help on an unknown command, as `todos help <name>` or `todos <name> --help`, SHALL be a usage error naming it. A rejected operation SHALL print the store's message on standard error. An internal error SHALL print the generic message and the path of the log file holding the detail, and SHALL NOT print the detail. An internal error on the server named by `TODOS_SERVER` SHALL say instead that the detail is in the server's log. A server that cannot be reached SHALL be an internal error whose detail is in the local log. An error caused by a flag or argument SHALL name it as the user typed it, such as `--per-page` rather than `per_page`, and SHALL state the rule broken in plain words. No message SHALL show the text of a parser or library error, a Go type or field name, or a bare `EOF`.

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
- **WHEN** `todos list --per-page 0` is run
- **THEN** the error names `--per-page`, not `per_page`
