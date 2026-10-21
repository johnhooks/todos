## MODIFIED Requirements

### Requirement: Adding an issue
`todos add <title>` SHALL add an issue and print it. Flags SHALL set its notes (`--notes`), priority (`--priority`, `-p`), who it waits on (`--wait-on`, repeatable, which also makes it `waiting`), who it is owed to (`--owed-to`, repeatable), due date (`--due`), snooze date (`--snooze`), parent (`--parent`), project (`--project`), source (`--source`) and links (`--link`, repeatable). `--notes -` SHALL read the notes from standard input. The issue and its links SHALL be added together or not at all.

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

### Requirement: Listing issues
`todos list` SHALL list issues using the store's defaults: `open` and `waiting`, not snoozed, in the store's order, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status, snoozed included), `--text` (the search), `--due` (on or before), `--parent`, `--top`, `--project`, `--label` (repeatable, all required), `--person` (a person), `--priority` (repeatable), `--link`, `--closed-since` (a date, from the start of that local day), `--snoozed` (include snoozed issues) and `--deleted` (only deleted issues). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. Each listed issue SHALL show its id, priority, status, title, and when set its due date, who it waits on, who it is owed to, its project, its labels and its sub-issue progress. When the page holds fewer issues than matched, the text output SHALL end with the page, the number of pages and the total. With `--json` the output SHALL be an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`.

#### Scenario: Default list
- **WHEN** `todos list` is run
- **THEN** open and waiting issues that are not snoozed are listed, and no others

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

### Requirement: Changing status
`todos done`, `todos drop` and `todos reopen` SHALL set each issue they are given to `done`, `dropped` or `open`. `todos wait <id> --on <person>` SHALL set the issue to `waiting` on exactly the people given, `--on` being repeatable, in place of whoever it waited on, and SHALL be rejected without `--on`. Each command SHALL print the issue after the change. A command given several ids SHALL change each in its own write, report each failure, and exit 1 if any failed.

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

### Requirement: Editing an issue
`todos edit <id>` SHALL change only the fields whose flags are given: `--title`, `--notes`, `--priority`, `--status`, `--wait-on`, `--owed-to`, `--due`, `--snooze`, `--parent` and `--project`. An empty value SHALL clear an optional field; `--priority none` SHALL clear priority; `--parent 0` and `--project ""` SHALL remove the parent and the project. `--notes -` SHALL read the notes from standard input. `--wait-on` and `--owed-to` SHALL be repeatable and SHALL replace who the issue waits on or is owed to with the people given; one empty value SHALL clear it, and an empty value given with others SHALL be a usage error. `todos edit` with no field flags SHALL be rejected.

#### Scenario: Clearing a due date
- **WHEN** `todos edit 4 --due ""` is run
- **THEN** issue 4 has no due date and its other fields are unchanged

#### Scenario: Nothing to change
- **WHEN** `todos edit 4` is run with no field flags
- **THEN** it prints a usage error and exits 2

#### Scenario: Owed to no one
- **WHEN** issue 4 is owed to `Sam Lee` and `Alex Kim` and `todos edit 4 --owed-to ""` is run
- **THEN** issue 4 is owed to no one and its other fields are unchanged

### Requirement: JSON output
Every command given `--json` SHALL print one JSON value on standard output instead of text: an issue, project or person list as an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`, a label list as an array, the links printed by `link` and `unlink` as an array, a single issue, project or person as an object, and for a command over several ids an array of the changed issues. A link SHALL carry `id`, `kind`, `ref` and `url`, and its cached title, state and checked time when set. An issue's `waiting_on` and `owed_to` SHALL each be a list of people, each with `id` and `name`. A person SHALL carry `id`, `name`, `created_at` and `updated_at`, and `email`, `github`, `linear_id`, `slack_id`, `notes`, `private_notes` and `deleted_at` when set. Field names SHALL be snake_case, unset optional fields SHALL be omitted, dates SHALL be `YYYY-MM-DD` and times RFC 3339 in UTC. `--json` SHALL take effect wherever it appears among the arguments before a `--`, including after a flag that is in error. With `--json`, a failed command SHALL print exactly one object to standard error: `error`, holding `code`, `message` and, for an error about one input, `field`. A command over several ids, labels or links that fails on more than one SHALL describe the first failure in `error` and add `errors`, an array holding every failure in order, each with `code`, `message`, `field` when set, and `target`, the id, label or link it concerns as given.

#### Scenario: List as JSON
- **WHEN** `todos list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are issues, each with `id`, `title` and `status`

#### Scenario: Project list as JSON
- **WHEN** `todos project list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are projects, each with `id`, `name` and `status`, and whose `view` holds the default filters and sort

#### Scenario: Person as JSON
- **WHEN** person 3, `Sam Lee` with the GitHub login `samlee` and no email, is shown with `todos person show 3 --json`
- **THEN** standard output parses as a JSON object with `id` 3, `name` `Sam Lee`, `github` `samlee`, and no `email` key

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

### Requirement: People
`todos person add <name>` SHALL create a person, with `--email`, `--github`, `--linear-id`, `--slack-id`, `--notes` and `--private-notes`, `-` reading either from standard input; giving `-` to both SHALL be a usage error. `todos person list` SHALL list people using the store's defaults: not deleted, by name, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--deleted` (only deleted people), `--text` (the search), and `--email`, `--github`, `--linear-id` and `--slack-id`, each matching that identity as the store reads it. `--sort <field>`, `--desc`, `--page`, `--per-page` and `--view` SHALL work as they do for `project list`, and `--view` SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. When the page holds fewer people than matched, the text output SHALL end with the page, the number of pages and the total. `todos person show <person>` SHALL print the person, their identities, their notes, their private notes under a heading of their own, and every open and waiting issue that waits on them or is owed to them, snoozed ones included and shown as snoozed; with `--json` the person SHALL carry those issues as `issues`. `todos person edit <person>` SHALL change only the fields whose flags are given: `--name`, `--email`, `--github`, `--linear-id`, `--slack-id`, `--notes` and `--private-notes`; an empty value SHALL clear an identity, the notes or the private notes, and an edit with no field SHALL be a usage error. `todos person rm`, `restore` and `purge` SHALL delete, restore and purge a person, `purge` needing `--yes`.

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
