## ADDED Requirements

### Requirement: Project colour
Every project SHALL have a colour, one of Live's clip colours by name, in this order: `rose`, `orange`, `ochre`, `yellow`, `lime`, `green`, `mint`, `aqua`, `sky`, `blue`, `lavender`, `violet`, `magenta`, `white`. A new project SHALL get the colour the fewest live projects have, the earliest in that order on a tie, so projects get different colours until every colour is used. The colour SHALL NOT change when the project is updated, deleted or restored, and SHALL NOT be set by a caller. A project SHALL carry its colour wherever it is returned, in the command line's output and the API's. Projects that exist before colours arrive SHALL be given them in the order they were created, coming round again after the last.

#### Scenario: Next colour
- **WHEN** three projects are created in turn, with none before them
- **THEN** the first is `rose`, the second `orange` and the third `ochre`

#### Scenario: Colours come round again
- **WHEN** 14 live projects hold one colour each and another project is created
- **THEN** the new project is `rose`

#### Scenario: A deleted project's colour is free
- **WHEN** projects coloured `rose`, `orange` and `ochre` exist, the `orange` one is deleted, and a project is created
- **THEN** the new project is `orange`

#### Scenario: Projects before colours
- **WHEN** a database holding two projects, made in turn, is upgraded
- **THEN** the older project is `rose` and the newer `orange`

#### Scenario: Colour in output
- **WHEN** project `Billing`, coloured `rose`, is shown with `todos project show billing`, and again with `--json`
- **THEN** the text shows its colour as `rose`, and the JSON carries `color` `rose`
