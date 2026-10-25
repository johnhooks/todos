## MODIFIED Requirements

### Requirement: Commands
`todos` SHALL offer these commands. Issues use flat verbs: `add`, `list`, `show`, `edit`, `start`, `done`, `drop`, `reopen`, `wait`, `comment`, `label`, `unlabel`, `labels`, `relate`, `unrelate`, `link`, `unlink`, `rm`, `restore`, `purge` and `today`. Projects sit under `project`: `project add`, `project list`, `project show`, `project edit`, `project rm`, `project restore` and `project purge`. People sit under `person`: `person add`, `person list`, `person show`, `person edit`, `person rm`, `person restore` and `person purge`. `serve` runs the HTTP API that `http-api` describes, the MCP server that `mcp` describes, and the pages that `web` describes. `mcp` serves the same MCP server over standard input and output, for a client that launches it. `todos --help` and `todos <command> --help` SHALL describe the commands and their flags. `todos --version` SHALL print the version.

#### Scenario: Help
- **WHEN** `todos --help` is run
- **THEN** it lists every command and exits 0

#### Scenario: Unknown command
- **WHEN** `todos finish 4` is run
- **THEN** it prints a usage error naming `finish` and exits 2

### Requirement: Listing issues
`todos list` SHALL list issues using the store's defaults: `open`, `doing` and `waiting`, not snoozed, in the store's order, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status, snoozed included), `--text` (the search), `--due` (on or before), `--parent`, `--top`, `--project`, `--label` (repeatable, all required), `--person` (a person), `--priority` (repeatable), `--link`, `--closed-since` (a date, from the start of that local day), `--snoozed` (include snoozed issues) and `--deleted` (only deleted issues). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. Each listed issue SHALL show its id, priority, status, title, and when set its due date, who it waits on, who it is owed to, the day it was picked for today, its project, its labels and its sub-issue progress. When the page holds fewer issues than matched, the text output SHALL end with the page, the number of pages and the total. With `--json` the output SHALL be an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`.

#### Scenario: Default list
- **WHEN** `todos list` is run
- **THEN** open, doing and waiting issues that are not snoozed are listed, and no others

#### Scenario: Waiting on a person
- **WHEN** person `QA` exists and `todos list --person qa` is run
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
- **THEN** open, doing and waiting issues of urgent or high priority are listed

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

### Requirement: Showing an issue
`todos show <id>` SHALL print every field of the issue that is set, its parent, its project, its labels, its sub-issues, its links and its comments with their times, and, for an issue that has been doing, when its current stretch began and its time doing in all, in hours and minutes. A deleted issue SHALL be shown marked as deleted.

#### Scenario: Show
- **WHEN** `todos show 4` is run and issue 4 has two sub-issues and a comment
- **THEN** the output includes the title, status, both sub-issues and the comment

#### Scenario: Missing issue
- **WHEN** `todos show 99` is run and there is no issue 99
- **THEN** it prints `Issue 99 does not exist.` and exits 1

#### Scenario: Time doing
- **WHEN** issue 4 was `doing` for 30 minutes yesterday, is set to `doing` again at 09:00, and `todos show 4` is run at 10:00
- **THEN** the output shows it doing since 09:00 today, and `1h 30m` doing in all

### Requirement: Changing status
`todos start`, `todos done`, `todos drop` and `todos reopen` SHALL set each issue they are given to `doing`, `done`, `dropped` or `open`. `todos wait <id> --on <person>` SHALL set the issue to `waiting` on exactly the people given, `--on` being repeatable, in place of whoever it waited on, and SHALL be rejected without `--on`. Each command SHALL print the issue after the change. A command given several ids SHALL change each in its own write, report each failure, and exit 1 if any failed.

#### Scenario: Done
- **WHEN** `todos done 4` is run on an open issue
- **THEN** issue 4 is `done` with a closed time, and is printed

#### Scenario: Several ids, one missing
- **WHEN** `todos done 4 99` is run and there is no issue 99
- **THEN** issue 4 is `done`, an error names issue 99, and it exits 1

#### Scenario: Wait without a person
- **WHEN** `todos wait 4` is run
- **THEN** it prints a usage error saying `--on` is required, exits 2, and issue 4 is unchanged

#### Scenario: Waiting on two people
- **WHEN** issue 4 waits on `QA` and `todos wait 4 --on "Sam Lee" --on "Alex Kim"` is run
- **THEN** issue 4 is `waiting` on `Sam Lee` and `Alex Kim`, and no longer on `QA`

#### Scenario: Start
- **WHEN** `todos start 4` is run on an open issue that is not picked
- **THEN** issue 4 is `doing` and picked for today, and is printed
