## ADDED Requirements

### Requirement: Naming a project
A project given on the command line, as an argument or with `--project`, SHALL be read as an id when it is a positive whole number, and otherwise as a name ignoring case, found among live and deleted projects alike. A command given a project by name SHALL then behave exactly as if given its id: the same output, and the same error when the project is in the wrong state for the command. A project id that does not exist SHALL fail as not found, including in `list --project`.

#### Scenario: Deleted project by name
- **WHEN** project `Billing` (id 2) is deleted and `todos project show billing` is run
- **THEN** it prints project 2 marked as deleted, as `todos project show 2` does

#### Scenario: Wrong state by name
- **WHEN** project `Billing` is live and `todos project restore billing` is run
- **THEN** it fails with the same conflict as `todos project restore` given its id, and exits 1

#### Scenario: Missing id in a list
- **WHEN** no project has id 99 and `todos list --project 99` is run
- **THEN** it prints that project 99 does not exist and exits 1
