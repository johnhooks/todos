## MODIFIED Requirements

### Requirement: Projects
`todos project add <name>` SHALL create a project, with `--description`, `--status` and `--target` (a date). `todos project list` SHALL list projects using the store's defaults: `active` and `paused`, not deleted, in the store's order, every match on one page, each with its open and closed issue counts. Flags SHALL add filters to the view: `--status` (repeatable), `--all` (every status), `--deleted` (only deleted projects) and `--text` (the search). `--sort <field>` and `--desc` SHALL set the sort, and `--page` and `--per-page` the page. `--view <json>` SHALL take a whole view as JSON, `-` reading it from standard input; it SHALL NOT be combined with the filter, sort or page flags. When the store rejects a filter built from a flag, the error SHALL name that flag. When the page holds fewer projects than matched, the text output SHALL end with the page, the number of pages and the total. `todos project show <project>` SHALL print the project and its open and waiting issues. `todos project edit <project>` SHALL change only the fields whose flags are given: `--name`, `--description`, `--status` and `--target`. `todos project rm`, `restore` and `purge` SHALL delete, restore and purge a project, `purge` needing `--yes`. Wherever a project is named, by these commands or by `--project` on issues, it SHALL be accepted as an id or as a name ignoring case.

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

### Requirement: JSON output
Every command given `--json` SHALL print one JSON value on standard output instead of text: an issue or project list as an object holding `items`, `total`, `page`, `per_page`, `total_pages` and `view`, a label list as an array, a single issue or project as an object, and for a command over several ids an array of the changed issues. Field names SHALL be snake_case, unset optional fields SHALL be omitted, dates SHALL be `YYYY-MM-DD` and times RFC 3339 in UTC. With `--json`, an error SHALL be printed to standard error as an object with `code`, `message` and, for invalid input, `field`.

#### Scenario: List as JSON
- **WHEN** `todos list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are issues, each with `id`, `title` and `status`

#### Scenario: Project list as JSON
- **WHEN** `todos project list --json` is run
- **THEN** standard output parses as a JSON object whose `items` are projects, each with `id`, `name` and `status`, and whose `view` holds the default filters and sort

#### Scenario: Error as JSON
- **WHEN** `todos show 99 --json` is run and there is no issue 99
- **THEN** standard error holds `{"error":{"code":"not_found","message":"Issue 99 does not exist."}}` and it exits 1
