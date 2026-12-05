# cli Specification

## Purpose

The `todos` command line reads and changes the list from a terminal, for John and for any Claude session with shell access, through the same store and rules as every other layer.

## Requirements

### Requirement: Commands
`todos` SHALL offer these commands. Issues use flat verbs: `add`, `list`, `show`, `edit`, `start`, `done`, `drop`, `reopen`, `wait`, `comment`, `label`, `unlabel`, `labels`, `relate`, `unrelate`, `link`, `unlink`, `rm`, `restore`, `purge` and `today`. Changing a comment sits under `comment`: `comment edit`, `comment rm`, `comment restore` and `comment purge`, each taking the comment's id. Projects sit under `project`: `project add`, `project list`, `project show`, `project edit`, `project rm`, `project restore` and `project purge`. People sit under `person`: `person add`, `person list`, `person show`, `person edit`, `person rm`, `person restore` and `person purge`. `serve` runs the HTTP API that `http-api` describes, the MCP server that `mcp` describes, and the pages that `web` describes. `mcp` serves the same MCP server over standard input and output, for a client that launches it. `todos --help` and `todos <command> --help` SHALL describe the commands and their flags. `todos --version` SHALL print the version.

#### Scenario: Help
- **WHEN** `todos --help` is run
- **THEN** it lists every command and exits 0

#### Scenario: Unknown command
- **WHEN** `todos finish 4` is run
- **THEN** it prints a usage error naming `finish` and exits 2

### Requirement: Database and entry point
Every command SHALL use the database named by `TODOS_DB`, or the default location when it is unset. When `TODOS_SERVER` names a server's address, every command but `serve` SHALL instead send its operations to that server, with the same results, output and exit codes, and SHALL NOT open a database file. A `TODOS_SERVER` that is not an `http` or `https` address, or is `http` with a host that is not a loopback address, SHALL be refused before anything is sent. Every write SHALL record `cli` as its entry point, against a server too, except a write made through `mcp`, which records `mcp` and only the reason its tool call gives, as `mcp` describes. A write command given `--reason` SHALL record that reason with the write, and an invalid reason SHALL be rejected once, before any write. Help, `help <command>`, `<command> --help` and `--version` SHALL NOT open or create the database, its directory or the log file, or contact a server.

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

### Requirement: Adding an issue
`todos add <title>` SHALL add an issue and print it. Flags SHALL set its notes (`--notes`), priority (`--priority`, `-p`), who it waits on (`--wait-on`, repeatable, which also makes it `waiting`), who it is owed to (`--owed-to`, repeatable), due date (`--due`), snooze date (`--snooze`), parent (`--parent`), project (`--project`), source (`--source`), links (`--link`, repeatable), and whether it is picked for today (`--today`). `--notes -` SHALL read the notes from standard input. The issue and its links SHALL be added together or not at all.

`todos add` SHALL also accept `--status`, including `someday`, with the same values and validation as editing. Omission SHALL preserve existing open/waiting defaults. Combining an explicit status with waiting-on people SHALL follow the store rules rather than silently replacing the chosen status.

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

#### Scenario: Capture a possibility
- **WHEN** `todos add "Try an alternative build tool" --status someday` is run
- **THEN** the issue is added and printed as someday

### Requirement: Listing issues
`todos list` SHALL list issues using the store's defaults: `open`, `doing` and `waiting`, not snoozed, in the store's order, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status, snoozed included), `--text` (the search), `--due` (on or before), `--parent`, `--top`, `--project`, `--label` (repeatable, all required), `--person` (a person), `--priority` (repeatable), `--link`, `--closed-since` (a date, from the start of that local day), `--snoozed` (include snoozed issues) and `--deleted` (only deleted issues). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. Each listed issue SHALL show its id, priority, status, title, and when set its due date, who it waits on, who it is owed to, the day it was picked for today, its project, its labels and its sub-issue progress. When the page holds fewer issues than matched, the text output SHALL end with the page, the number of pages and the total. With `--json` the output SHALL be an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`.

`--status someday` SHALL select someday issues, and `--all` SHALL include them. Default project and person detail issue lists SHALL remain open, doing and waiting work; use explicit issue-list status filters to find someday work for those entities.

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

#### Scenario: Find possibilities from the command line
- **WHEN** `todos list --status someday` is run
- **THEN** the list requests someday issues and displays their status

### Requirement: Showing an issue
`todos show <id>` SHALL print every field of the issue that is set, its parent, its project, its labels, its sub-issues, its links and its comments, each with its id, the time it was added, its entry point, the reason of the change it is attached to, if any, and a mark when it has been edited, and, for an issue that has been doing, when its current stretch began and its time doing in all, in hours and minutes. A deleted issue SHALL be shown marked as deleted.

#### Scenario: Show
- **WHEN** `todos show 4` is run and issue 4 has two sub-issues and a comment
- **THEN** the output includes the title, status, both sub-issues and the comment

#### Scenario: Missing issue
- **WHEN** `todos show 99` is run and there is no issue 99
- **THEN** it prints `Issue 99 does not exist.` and exits 1

#### Scenario: Time doing
- **WHEN** issue 4 was `doing` for 30 minutes yesterday, is set to `doing` again at 09:00, and `todos show 4` is run at 10:00
- **THEN** the output shows it doing since 09:00 today, and `1h 30m` doing in all

#### Scenario: Comment details
- **WHEN** `todos show 4` is run and issue 4's comment 12 was added through `mcp:~/Projects/acme` with a change whose reason is `shipped`, then edited
- **THEN** the output shows comment 12 with its id, its time, `mcp:~/Projects/acme`, `shipped` and an edited mark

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

### Requirement: Editing an issue
`todos edit <id>` SHALL change only the fields whose flags are given: `--title`, `--notes`, `--priority`, `--status`, `--wait-on`, `--owed-to`, `--due`, `--snooze`, `--today`, `--parent` and `--project`. An empty value SHALL clear an optional field; `--priority none` SHALL clear priority; `--parent 0` and `--project ""` SHALL remove the parent and the project. `--notes -` SHALL read the notes from standard input. `--today` SHALL pick the issue for today, and `--today=false` SHALL unpick it. `--wait-on` and `--owed-to` SHALL be repeatable and SHALL replace who the issue waits on or is owed to with the people given; one empty value SHALL clear it, and an empty value given with others SHALL be a usage error. `todos edit` with no field flags SHALL be rejected.

`--status someday` SHALL set an issue aside; `--status open` or `todos reopen` SHALL promote it without picking it. Status help SHALL include someday.

#### Scenario: Clearing a due date
- **WHEN** `todos edit 4 --due ""` is run
- **THEN** issue 4 has no due date and its other fields are unchanged

#### Scenario: Nothing to change
- **WHEN** `todos edit 4` is run with no field flags
- **THEN** it prints a usage error and exits 2

#### Scenario: Owed to no one
- **WHEN** issue 4 is owed to `Sam Lee` and `Alex Kim` and `todos edit 4 --owed-to ""` is run
- **THEN** issue 4 is owed to no one and its other fields are unchanged

#### Scenario: Picking an issue
- **WHEN** `todos edit 4 --today` is run on an open issue
- **THEN** issue 4 is picked for today and printed with the day it was picked

#### Scenario: Unpicking an issue
- **WHEN** issue 4 is picked and `todos edit 4 --today=false` is run
- **THEN** issue 4 is no longer picked

#### Scenario: Picking a closed issue
- **WHEN** issue 9 is done and `todos edit 9 --today` is run
- **THEN** it prints that a done or dropped issue cannot be picked for today, and exits 1

#### Scenario: Set aside from the command line
- **WHEN** `todos edit 4 --status someday` is run
- **THEN** the requested status is sent to the service and the resulting issue is printed

### Requirement: Dates
Date flags SHALL accept `YYYY-MM-DD`, `today` and `tomorrow`, judged by the local calendar date. Any other value SHALL be rejected as invalid input naming the flag.

#### Scenario: Snooze until tomorrow
- **WHEN** `todos edit 4 --snooze tomorrow` is run on 2026-10-14
- **THEN** issue 4 is snoozed until `2026-10-15`

#### Scenario: Unreadable date
- **WHEN** `todos add "x" --due friday` is run
- **THEN** it prints an error naming `--due`, exits 1, and nothing is added

### Requirement: Comments and labels
`todos comment <id> <text>` SHALL add a comment to the issue; `-` as the text SHALL read it from standard input. `todos comment edit <comment-id> <text>` SHALL replace a comment's body, with `-` reading it from standard input. `todos comment rm`, `todos comment restore` and `todos comment purge` SHALL each take one or more comment ids and delete, restore or purge each as the store does; `comment purge` SHALL refuse to run without `--yes`, as `purge` does, since it cannot be undone. `todos label <id> <name>...` SHALL add each label and `todos unlabel <id> <name>...` SHALL remove each. `todos labels` SHALL list every label with its number of open, doing and waiting issues.

#### Scenario: Labelling
- **WHEN** `todos label 4 review urgent-fix` is run
- **THEN** issue 4 carries both labels

#### Scenario: Label counts
- **WHEN** `todos labels` is run and two open issues carry `review`
- **THEN** `review` is listed with 2

#### Scenario: Editing a comment from the command line
- **WHEN** `todos comment edit 12 "QA on Friday"` is run
- **THEN** comment 12 has that body and the command prints it

#### Scenario: Deleting and restoring a comment
- **WHEN** `todos comment rm 12` is run, then `todos comment restore 12`
- **THEN** issue 4's comments leave out comment 12 after the first and include it again after the second

### Requirement: Deleting, restoring and purging issues
`todos rm <id>` SHALL delete the issue with its sub-issues, `todos restore <id>` SHALL restore it, and `todos purge <id>` SHALL purge a deleted issue for good. `todos purge` without `--yes` SHALL change nothing and say that `--yes` is needed.

#### Scenario: Delete and restore
- **WHEN** `todos rm 4` and then `todos restore 4` are run
- **THEN** issue 4 and its sub-issues are listed again

#### Scenario: Purge needs confirmation
- **WHEN** `todos purge 4` is run on a deleted issue without `--yes`
- **THEN** issue 4 is unchanged, the output says `--yes` is needed, and it exits 2

### Requirement: Projects
`todos project add <name>` SHALL create a project, with `--description`, `--status` and `--target` (a date). `todos project list` SHALL list projects using the store's defaults: `active` and `paused`, not deleted, in the store's order, a page at a time as `list-query` pages, each with its open and closed issue counts. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status), `--deleted` (only deleted projects) and `--text` (the search). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. When the page holds fewer projects than matched, the text output SHALL end with the page, the number of pages and the total. `todos project show <project>` SHALL print the project and every open, doing and waiting issue in it, snoozed ones included and shown as snoozed, so the issues listed agree with the counts shown. `todos project edit <project>` SHALL change only the fields whose flags are given: `--name`, `--description`, `--status` and `--target`. `todos project rm`, `restore` and `purge` SHALL delete, restore and purge a project, `purge` needing `--yes`. Wherever a project is named, by these commands or by `--project` on issues, it SHALL be accepted as an id or as a name ignoring case.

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
Every command given `--json` SHALL print one JSON value on standard output instead of text: an issue, project or person list as an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`, a label list as an array, the links printed by `link` and `unlink` as an array, a single issue, project or person as an object, and for a command over several ids an array of the changed issues. A link SHALL carry `id`, `kind`, `ref` and `url`, and its cached title, state and checked time when set. An issue's `waiting_on` and `owed_to` SHALL each be a list of people, each with `id` and `name`. A person SHALL carry `id`, `name`, `created_at` and `updated_at`, and when set `email`, `github`, `linear_id` and `slack_id`, each a list, `notes`, `private_notes` and `deleted_at`. Field names SHALL be snake_case, unset optional fields SHALL be omitted, dates SHALL be `YYYY-MM-DD` and times RFC 3339 in UTC. `--json` SHALL take effect wherever it appears among the arguments before a `--`, including after a flag that is in error. With `--json`, a failed command SHALL print exactly one object to standard error: `error`, holding `code`, `message` and, for an error about one input, `field`. A command over several ids, labels or links that fails on more than one SHALL describe the first failure in `error` and add `errors`, an array holding every failure in order, each with `code`, `message`, `field` when set, and `target`, the id, label or link it concerns as given.

#### Scenario: List as JSON
- **WHEN** `todos list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are issues, each with `id`, `title` and `status`

#### Scenario: Project list as JSON
- **WHEN** `todos project list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are projects, each with `id`, `name` and `status`, and whose `view` holds the default filters and sort

#### Scenario: Person as JSON
- **WHEN** person 3, `Sam Lee` with the GitHub login `samlee` and no email, is shown with `todos person show 3 --json`
- **THEN** standard output parses as a JSON object with `id` 3, `name` `Sam Lee`, `github` `["samlee"]`, and no `email` key

#### Scenario: Links as JSON
- **WHEN** `todos link 4 https://github.com/acme/repo/pull/12 --json` is run
- **THEN** standard output parses as a JSON array of issue 4's links, one with `kind` `github_pr`, `ref` `acme/repo#12` and that URL

#### Scenario: Error as JSON
- **WHEN** `todos show 99 --json` is run and there is no issue 99
- **THEN** standard error holds `{"error":{"code":"issue_not_found","message":"Issue 99 does not exist."}}` and it exits 1

#### Scenario: Flag error before --json
- **WHEN** `todos list --bogus --json` is run
- **THEN** standard error holds one JSON object with code `usage` naming `--bogus`, and it exits 2

#### Scenario: Several failures as JSON
- **WHEN** `todos done 98 99 --json` is run and neither issue exists
- **THEN** standard output holds `[]`, standard error holds one JSON object whose `error` is the failure for 98 and whose `errors` lists the failures for `98` and `99`, and it exits 1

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

### Requirement: Command log
Each command SHALL be logged once when it finishes, with the command's name, its exit code and its duration, and without its arguments or flag values. Help, `help <command>`, `<command> --help` and `--version` SHALL NOT be logged.

#### Scenario: Logged command
- **WHEN** `todos add "Reply on ABC-123"` is run
- **THEN** the log holds an entry for command `add` with exit code 0, and no line contains `Reply on ABC-123`

#### Scenario: Help not logged
- **WHEN** `todos --version` is run
- **THEN** the log gains no entry

### Requirement: Text output
Text output SHALL print a control character other than a line break, or a bidirectional embedding, override or isolate character, from a stored value as a visible escape such as `\x1b` or `‮`, so a stored value cannot move the cursor, change the terminal or reorder the line. A tab in a single-line value SHALL be printed as an escape too, so it cannot start a new column. JSON output SHALL print values unchanged.

#### Scenario: Escape stored before the rules
- **WHEN** an issue stored before the text rules has a title holding an ESC character and `todos list` is run
- **THEN** the row prints the title with `\x1b` in place of the ESC character, and the rest of the row is intact

#### Scenario: JSON unchanged
- **WHEN** the same issue is shown with `todos show 4 --json`
- **THEN** the title in the JSON holds the ESC character, escaped as JSON escapes it

### Requirement: Naming a project
A project given on the command line, as an argument or with `--project`, SHALL be read as an id when it is a positive whole number, and otherwise as a name ignoring case, found among live and deleted projects alike. A command given a project by name SHALL then behave exactly as if given its id: the same output, and the same error when the project is in the wrong state for the command. A project id that does not exist SHALL fail with `project_not_found`, including in `list --project`.

#### Scenario: Deleted project by name
- **WHEN** project `Billing` (id 2) is deleted and `todos project show billing` is run
- **THEN** it prints project 2 marked as deleted, as `todos project show 2` does

#### Scenario: Wrong state by name
- **WHEN** project `Billing` is live and `todos project restore billing` is run
- **THEN** it fails with `project_not_deleted`, as `todos project restore` given its id does, and exits 1

#### Scenario: Missing id in a list
- **WHEN** no project has id 99 and `todos list --project 99` is run
- **THEN** it prints that project 99 does not exist and exits 1

### Requirement: People
`todos person add <name>` SHALL create a person, with `--email`, `--github`, `--linear-id` and `--slack-id`, each repeatable, `--notes` and `--private-notes`, `-` reading either from standard input; giving `-` to both SHALL be a usage error. `todos person list` SHALL list people using the store's defaults: not deleted, by name, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--deleted` (only deleted people), `--text` (the search), and `--email`, `--github`, `--linear-id` and `--slack-id`, each matching that identity as the store reads it. `--sort <field>`, `--desc`, `--page`, `--per-page` and `--view` SHALL work as they do for `project list`, and `--view` SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. When the page holds fewer people than matched, the text output SHALL end with the page, the number of pages and the total. `todos person show <person>` SHALL print the person, their identities, their notes, their private notes under a heading of their own, and every open, doing and waiting issue that waits on them or is owed to them, snoozed ones included and shown as snoozed; with `--json` the person SHALL carry those issues as `issues`. `todos person edit <person>` SHALL change only the fields whose flags are given: `--name`, `--email`, `--github`, `--linear-id`, `--slack-id`, `--notes` and `--private-notes`. An identity flag SHALL replace that service's list with the values given; one empty value SHALL clear it, and an empty value given with others SHALL be a usage error. An empty value SHALL clear the notes or the private notes, and an edit with no field SHALL be a usage error. A person's identities in a service SHALL print joined with `, `. `todos person rm`, `restore` and `purge` SHALL delete, restore and purge a person, `purge` needing `--yes`.

#### Scenario: Adding a person
- **WHEN** `todos person add "Sam Lee" --github @samlee --slack-id u0123abcd` is run
- **THEN** it prints person `Sam Lee` with the GitHub login `samlee` and the Slack id `U0123ABCD`

#### Scenario: Finding someone by an identity
- **WHEN** people `Sam Lee`, with the GitHub login `samlee`, and `Alex Kim` exist and `todos person list --github @SamLee` is run
- **THEN** only `Sam Lee` is printed

#### Scenario: Clearing an identity
- **WHEN** `Sam Lee` has an email and a GitHub login and `todos person edit "sam lee" --email ""` is run
- **THEN** they have no email and keep the GitHub login

#### Scenario: Notes from standard input
- **WHEN** `todos person edit 3 --notes -` is run with `Prefers async reviews` on standard input
- **THEN** person 3's notes are `Prefers async reviews`

#### Scenario: Private notes shown apart
- **WHEN** person 3 has notes `Owns the billing service` and private notes `Ready for a lead role`, and `todos person show 3` is run
- **THEN** it prints the notes under `Notes:` and the private notes under `Private notes:`

#### Scenario: Both notes from standard input
- **WHEN** `todos person edit 3 --notes - --private-notes -` is run
- **THEN** it prints a usage error, exits 2, and person 3 is unchanged

#### Scenario: Purge without confirmation
- **WHEN** deleted person 3 exists and `todos person purge 3` is run
- **THEN** it prints a usage error asking for `--yes`, exits 2, and person 3 still exists

#### Scenario: Paged people
- **WHEN** 5 people exist and `todos person list --per-page 2` is run
- **THEN** the first two people by name are printed, followed by `Page 1 of 3, 5 people.`

#### Scenario: What waits on a person
- **WHEN** open issue 4 waits on person 3, snoozed issue 7 is owed to person 3, done issue 9 was owed to person 3, and `todos person show 3` is run
- **THEN** it lists issues 4 and 7, issue 7 shown as snoozed, and not issue 9

#### Scenario: Two emails
- **WHEN** `todos person add "Sam Lee" --email sam@example.com --email sam@home.example` is run
- **THEN** it prints person `Sam Lee` with both emails, joined with `, `

### Requirement: Naming a person
A person given on the command line, as an argument or with `--wait-on`, `--owed-to`, `--on` or `--person`, SHALL be read as an id when it is a positive whole number, and otherwise as a name ignoring case, found among live and deleted people alike. A command given a person by name SHALL then behave exactly as if given its id: the same output, and the same error when the person is in the wrong state for the command. A person that does not exist SHALL fail with `person_not_found`, including in `list --person`.

#### Scenario: Deleted person by name
- **WHEN** person `Sam Lee` (id 2) is deleted and `todos person show "sam lee"` is run
- **THEN** it prints person 2 marked as deleted, as `todos person show 2` does

#### Scenario: Unknown person
- **WHEN** `todos person show Nobody --json` is run and no person has that name
- **THEN** standard error holds an error with code `person_not_found`, and it exits 1

#### Scenario: Waiting on someone by name
- **WHEN** person `Sam Lee` has id 2 and `todos wait 4 --on "sam lee"` is run
- **THEN** issue 4 waits on person 2, as with `todos wait 4 --on 2`

#### Scenario: Missing id in a list
- **WHEN** no person has id 99 and `todos list --person 99` is run
- **THEN** it prints that person 99 does not exist and exits 1

### Requirement: Today
`todos today` SHALL list every issue picked for today, in the store's order, printed as `todos list` prints issues and with `--json` as the object `todos list --json` prints, and SHALL NEVER page: every pick SHALL be listed at once. It SHALL only list, taking no arguments; an issue is picked with `todos add --today` or `todos edit <id> --today`, and unpicked with `todos edit <id> --today=false`. A picked issue SHALL be shown with the day it was picked only when that day is before today, so an issue carried over says since when and a pick made today shows no day. With `--json`, every pick SHALL keep its `today_since`.

#### Scenario: What today holds
- **WHEN** issue 4 is picked, issue 5 is not, and `todos today` is run
- **THEN** issue 4 is listed and issue 5 is not

#### Scenario: Every pick on one page
- **WHEN** 35 issues are picked and `todos today` is run
- **THEN** all 35 are listed, with no page line

#### Scenario: Carried over
- **WHEN** issue 4 was picked on 2026-10-23 and `todos today` is run on 2026-10-26
- **THEN** issue 4 is listed, shown as picked on `2026-10-23`

#### Scenario: Picked today
- **WHEN** issue 4 was picked on 2026-10-26 and `todos today` is run on 2026-10-26
- **THEN** issue 4 is listed with no pick day, and `todos today --json` gives it `today_since` `2026-10-26`

#### Scenario: Today only lists
- **WHEN** `todos today 4` is run
- **THEN** it prints a usage error and exits 2

### Requirement: Revisions in JSON records
Issue and person objects in command-line JSON output SHALL include numeric `revision`, including full nested records. Local and remote modes SHALL expose the same value. Lightweight references and ordinary text output SHALL keep their existing shape. Existing editing commands SHALL remain unconditional; this change SHALL NOT add a revision flag or silently read and retry conflicts.

#### Scenario: Revision available to a script
- **WHEN** a command returns an issue or person as JSON in local or remote mode
- **THEN** its full record contains the stored revision as an integer

### Requirement: A comment with a change
`todos edit`, `todos start`, `todos done`, `todos drop`, `todos reopen` and `todos wait` SHALL take `--comment <text>`, with `-` reading it from standard input, and store it with each issue's change as the store stores an update's comment, attached when the change changed the issue's fields. Given more than one issue, each SHALL get the same comment. `--comment` SHALL count as something to change for `todos edit`, so `todos edit <id> --comment <text>` alone adds a free comment.

#### Scenario: Done with context
- **WHEN** `todos done 4 --reason shipped --comment "Released in 2.7.0"` is run
- **THEN** issue 4 is done and its newest comment is `Released in 2.7.0`, attached to the change with reason `shipped`

#### Scenario: Comment alone through edit
- **WHEN** `todos edit 4 --comment "Pinged Dana"` is run
- **THEN** issue 4 has that comment with no attached change, and no usage error is printed
