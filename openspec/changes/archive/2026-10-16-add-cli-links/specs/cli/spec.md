## MODIFIED Requirements

### Requirement: Commands
`todos` SHALL offer these commands. Issues use flat verbs: `add`, `list`, `show`, `edit`, `done`, `drop`, `reopen`, `wait`, `comment`, `label`, `unlabel`, `labels`, `relate`, `unrelate`, `link`, `unlink`, `rm`, `restore` and `purge`. Projects sit under `project`: `project add`, `project list`, `project show`, `project edit`, `project rm`, `project restore` and `project purge`. `todos --help` and `todos <command> --help` SHALL describe the commands and their flags. `todos --version` SHALL print the version.

#### Scenario: Help
- **WHEN** `todos --help` is run
- **THEN** it lists every command and exits 0

#### Scenario: Unknown command
- **WHEN** `todos finish 4` is run
- **THEN** it prints a usage error naming `finish` and exits 2

### Requirement: Adding an issue
`todos add <title>` SHALL add an issue and print it. Flags SHALL set its notes (`--notes`), priority (`--priority`, `-p`), who it waits on (`--wait-on`, which also makes it `waiting`), who it is owed to (`--owed-to`), due date (`--due`), snooze date (`--snooze`), parent (`--parent`), project (`--project`), source (`--source`) and links (`--link`, repeatable). `--notes -` SHALL read the notes from standard input. The issue and its links SHALL be added together or not at all.

#### Scenario: Add with flags
- **WHEN** `todos add "Reply on ABC-123" -p high --due 2026-10-20 --owed-to Sam` is run
- **THEN** an open issue with that title, priority `high`, due `2026-10-20` and owed to `Sam` is added and printed with its id

#### Scenario: Add waiting
- **WHEN** `todos add "Review acme/repo#12" --wait-on QA` is run
- **THEN** the issue is added with status `waiting`, waiting on `QA`

#### Scenario: Sub-issue in a project
- **WHEN** `todos add "Write tests" --parent 4` is run and issue 4 is in project `Billing`
- **THEN** the new issue is a sub-issue of 4 in `Billing`

#### Scenario: Add with links
- **WHEN** `todos add "Review acme/repo#12" --link https://github.com/acme/repo/pull/12 --link https://linear.app/acme/issue/ABC-123` is run
- **THEN** the issue is added linking to `acme/repo#12` and `ABC-123`

#### Scenario: Add with a bad link
- **WHEN** `todos add "Review acme/repo#12" --link "see the thing"` is run
- **THEN** it prints an error naming `see the thing`, adds nothing, and exits 1

### Requirement: JSON output
Every command given `--json` SHALL print one JSON value on standard output instead of text: an issue or project list as an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`, a label list as an array, the links printed by `link` and `unlink` as an array, a single issue or project as an object, and for a command over several ids an array of the changed issues. A link SHALL carry `id`, `kind`, `ref` and `url`, and its cached title, state and checked time when set. Field names SHALL be snake_case, unset optional fields SHALL be omitted, dates SHALL be `YYYY-MM-DD` and times RFC 3339 in UTC. With `--json`, an error SHALL be printed to standard error as an object with `code`, `message` and, for invalid input, `field`.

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
