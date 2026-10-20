## MODIFIED Requirements

### Requirement: JSON output
Every command given `--json` SHALL print one JSON value on standard output instead of text: an issue or project list as an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`, a label list as an array, the links printed by `link` and `unlink` as an array, a single issue or project as an object, and for a command over several ids an array of the changed issues. A link SHALL carry `id`, `kind`, `ref` and `url`, and its cached title, state and checked time when set. Field names SHALL be snake_case, unset optional fields SHALL be omitted, dates SHALL be `YYYY-MM-DD` and times RFC 3339 in UTC. `--json` SHALL take effect wherever it appears among the arguments before a `--`, including after a flag that is in error. With `--json`, a failed command SHALL print exactly one object to standard error: `error`, holding `code`, `message` and, for an error about one input, `field`. A command over several ids, labels or links that fails on more than one SHALL describe the first failure in `error` and add `errors`, an array holding every failure in order, each with `code`, `message`, `field` when set, and `target`, the id, label or link it concerns as given.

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
- **THEN** standard error holds `{"error":{"code":"issue_not_found","message":"Issue 99 does not exist."}}` and it exits 1

#### Scenario: Flag error before --json
- **WHEN** `todos list --bogus --json` is run
- **THEN** standard error holds one JSON object with code `usage` naming `--bogus`, and it exits 2

#### Scenario: Several failures as JSON
- **WHEN** `todos done 98 99 --json` is run and neither issue exists
- **THEN** standard output holds `[]`, standard error holds one JSON object whose `error` is the failure for 98 and whose `errors` lists the failures for `98` and `99`, and it exits 1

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
