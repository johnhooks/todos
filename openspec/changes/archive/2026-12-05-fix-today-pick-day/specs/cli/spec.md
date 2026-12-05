## MODIFIED Requirements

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
