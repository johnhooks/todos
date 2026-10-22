## MODIFIED Requirements

### Requirement: People
`todos person add <name>` SHALL create a person, with `--email`, `--github`, `--linear-id` and `--slack-id`, each repeatable, `--notes` and `--private-notes`, `-` reading either from standard input; giving `-` to both SHALL be a usage error. `todos person list` SHALL list people using the store's defaults: not deleted, by name, a page at a time as `list-query` pages. Flags SHALL add filters to the view: `--deleted` (only deleted people), `--text` (the search), and `--email`, `--github`, `--linear-id` and `--slack-id`, each matching that identity as the store reads it. `--sort <field>`, `--desc`, `--page`, `--per-page` and `--view` SHALL work as they do for `project list`, and `--view` SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. When the page holds fewer people than matched, the text output SHALL end with the page, the number of pages and the total. `todos person show <person>` SHALL print the person, their identities, their notes, their private notes under a heading of their own, and every open and waiting issue that waits on them or is owed to them, snoozed ones included and shown as snoozed; with `--json` the person SHALL carry those issues as `issues`. `todos person edit <person>` SHALL change only the fields whose flags are given: `--name`, `--email`, `--github`, `--linear-id`, `--slack-id`, `--notes` and `--private-notes`. An identity flag SHALL replace that service's list with the values given; one empty value SHALL clear it, and an empty value given with others SHALL be a usage error. An empty value SHALL clear the notes or the private notes, and an edit with no field SHALL be a usage error. A person's identities in a service SHALL print joined with `, `. `todos person rm`, `restore` and `purge` SHALL delete, restore and purge a person, `purge` needing `--yes`.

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
