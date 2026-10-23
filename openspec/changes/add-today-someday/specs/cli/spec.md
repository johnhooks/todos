## ADDED Requirements

### Requirement: Today and Someday
`todos today` with no ids SHALL list every issue in Today, as the store defines it, and `todos someday` with no ids every issue set aside for Someday, each in the store's order without paging, printed as `todos list` prints issues, and with `--json` as the object `todos list --json` prints. Given ids, `todos today <id>...` SHALL pick each issue for today, `todos someday <id>...` SHALL set each aside for Someday, and `todos anytime <id>...` SHALL take each out of Today and Someday, back to the list. Like `todos done`, each SHALL change every issue in its own write, print the issues after the change, report each failure, and exit 1 if any failed. A picked issue SHALL be shown with the day it was picked, so an issue carried over says since when.

#### Scenario: Picking two issues
- **WHEN** `todos today 4 7` is run on open issues
- **THEN** issues 4 and 7 are picked for today and printed

#### Scenario: What today holds
- **WHEN** issue 4 is picked, issue 5 was due yesterday, issue 6 is neither, and `todos today` is run
- **THEN** issues 4 and 5 are listed, and not issue 6

#### Scenario: Carried over
- **WHEN** issue 4 was picked on 2026-10-23 and `todos today` is run on 2026-10-26
- **THEN** issue 4 is listed, shown as picked on `2026-10-23`

#### Scenario: Setting aside
- **WHEN** `todos someday 4` is run
- **THEN** issue 4 is set aside, `todos list` no longer lists it, and `todos someday` does

#### Scenario: Back to the list
- **WHEN** issue 4 is picked and `todos anytime 4` is run
- **THEN** issue 4 is no longer picked, and `todos list` lists it

#### Scenario: Picking a closed issue
- **WHEN** issue 9 is done and `todos today 4 9` is run
- **THEN** issue 4 is picked, an error names issue 9, and it exits 1

## MODIFIED Requirements

### Requirement: Commands
`todos` SHALL offer these commands. Issues use flat verbs: `add`, `list`, `show`, `edit`, `done`, `drop`, `reopen`, `wait`, `comment`, `label`, `unlabel`, `labels`, `relate`, `unrelate`, `link`, `unlink`, `rm`, `restore`, `purge`, `today`, `someday` and `anytime`. Projects sit under `project`: `project add`, `project list`, `project show`, `project edit`, `project rm`, `project restore` and `project purge`. People sit under `person`: `person add`, `person list`, `person show`, `person edit`, `person rm`, `person restore` and `person purge`. `serve` runs the HTTP API that `http-api` describes and the MCP server that `mcp` describes. `mcp` serves the same MCP server over standard input and output, for a client that launches it. `todos --help` and `todos <command> --help` SHALL describe the commands and their flags. `todos --version` SHALL print the version.

#### Scenario: Help
- **WHEN** `todos --help` is run
- **THEN** it lists every command and exits 0

#### Scenario: Unknown command
- **WHEN** `todos finish 4` is run
- **THEN** it prints a usage error naming `finish` and exits 2

### Requirement: Adding an issue
`todos add <title>` SHALL add an issue and print it. Flags SHALL set its notes (`--notes`), priority (`--priority`, `-p`), who it waits on (`--wait-on`, repeatable, which also makes it `waiting`), who it is owed to (`--owed-to`, repeatable), due date (`--due`), snooze date (`--snooze`), parent (`--parent`), project (`--project`), source (`--source`), links (`--link`, repeatable), and whether it is picked for today (`--today`) or set aside for Someday (`--someday`). `--notes -` SHALL read the notes from standard input. The issue and its links SHALL be added together or not at all.

#### Scenario: Add with flags
- **WHEN** person `Sam` exists and `todos add "Reply on ABC-123" -p high --due 2026-10-20 --owed-to Sam` is run
- **THEN** an open issue with that title, priority `high`, due `2026-10-20` and owed to `Sam` is added and printed with its id

#### Scenario: Add waiting
- **WHEN** person `QA` exists and `todos add "Review acme/repo#12" --wait-on QA` is run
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

#### Scenario: Waiting on two people
- **WHEN** people `Sam Lee` and `Alex Kim` (id 4) exist and `todos add "Review acme/repo#12" --wait-on "sam lee" --wait-on 4` is run
- **THEN** the issue is added `waiting` on `Sam Lee` and `Alex Kim`

#### Scenario: Owed to someone unknown
- **WHEN** no person is named `Nobody` and `todos add "Send the notes" --owed-to Nobody` is run
- **THEN** it prints that person `Nobody` does not exist, adds nothing, and exits 1

#### Scenario: Add for today
- **WHEN** `todos add "Reply on ABC-123" --today` is run on 2026-10-23
- **THEN** an open issue is added, picked for today on `2026-10-23`

### Requirement: Listing issues
`todos list` SHALL list issues using the store's defaults: `open` and `waiting`, neither snoozed nor set aside for Someday, in the store's order, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status, snoozed and Someday included), `--text` (the search), `--due` (on or before), `--parent`, `--top`, `--project`, `--label` (repeatable, all required), `--person` (a person), `--priority` (repeatable), `--link`, `--closed-since` (a date, from the start of that local day), `--snoozed` (include snoozed issues) and `--deleted` (only deleted issues). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. Each listed issue SHALL show its id, priority, status, title, and when set its due date, who it waits on, who it is owed to, the day it was picked for today or that it is set aside for Someday, its project, its labels and its sub-issue progress. When the page holds fewer issues than matched, the text output SHALL end with the page, the number of pages and the total. With `--json` the output SHALL be an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`.

#### Scenario: Default list
- **WHEN** `todos list` is run
- **THEN** open and waiting issues that are neither snoozed nor set aside for Someday are listed, and no others

#### Scenario: Waiting on a person
- **WHEN** person `QA` exists and `todos list --person qa` is run
- **THEN** issues waiting on `QA` or owed to `QA` are listed

#### Scenario: Done today
- **WHEN** `todos list --status done --closed-since today` is run
- **THEN** every issue set to `done` today is listed

#### Scenario: Everything live
- **WHEN** `todos list --all` is run
- **THEN** every issue that is not deleted is listed, whether or not it is snoozed or set aside, whatever its status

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
