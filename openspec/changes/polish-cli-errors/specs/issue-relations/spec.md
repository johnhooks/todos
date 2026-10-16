## MODIFIED Requirements

### Requirement: Command line
`todos relate <id> --blocks <id>`, `--blocked-by <id>`, `--related <id>` or `--duplicate-of <id>` SHALL add the relation, given exactly one of those flags exactly once, and print both issues. A kind flag given twice, or given an id that is not a positive whole number, SHALL be a usage error. `todos relate --help` SHALL say for each kind flag which issue the relation runs from and to. `todos unrelate <id> <id>` SHALL remove the relation between them. `todos list --blocked` SHALL list blocked issues only. `todos show` SHALL print a Relations section. A listed issue that is blocked SHALL show `blocked by` and its blockers' ids among its details. In JSON, a listed issue SHALL carry `blocked_by` as an array of ids, and an issue's detail SHALL carry `relations`, each with `kind`, `issue_id`, `title` and `status`.

#### Scenario: Relate from the command line
- **WHEN** `todos relate 7 --blocked-by 4` is run
- **THEN** issue 4 blocks issue 7, both are printed, and it exits 0

#### Scenario: No kind given
- **WHEN** `todos relate 7 4` is run
- **THEN** it prints a usage error naming the four flags and exits 2

#### Scenario: Kind flag twice
- **WHEN** `todos relate 1 --related 2 --related 3` is run
- **THEN** it prints a usage error, relates nothing, and exits 2

#### Scenario: Id zero in a kind flag
- **WHEN** `todos relate 1 --blocks 0` is run
- **THEN** it prints a usage error and exits 2

#### Scenario: Blocked in the list
- **WHEN** issue 4 blocks issue 7 and `todos list` is run
- **THEN** issue 7's details include `blocked by 4`
