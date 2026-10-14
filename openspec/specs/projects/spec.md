# projects Specification

## Purpose

Projects group related issues from many sources under one name and goal, such as a migration or a release, so the list can be read by what the work is for.

## Requirements

### Requirement: Creating a project
A project SHALL have a name that is a single non-empty line, trimmed, and unique ignoring case. A description (markdown) and a target date (`YYYY-MM-DD`) SHALL be optional. A new project's status SHALL be `active` unless given.

#### Scenario: New project
- **WHEN** a project named `Billing migration` is created
- **THEN** it is stored with status `active` and no target date

#### Scenario: Duplicate name
- **WHEN** a project named `billing migration` is created and `Billing migration` exists
- **THEN** it is rejected

### Requirement: Project statuses
A project's status SHALL be one of `active`, `paused`, `done` or `dropped`. Setting `done` or `dropped` SHALL record when it was closed; setting it back to `active` or `paused` SHALL clear that time. Projects SHALL never be deleted.

#### Scenario: Unknown status
- **WHEN** a project is set to status `archived`
- **THEN** the change is rejected

#### Scenario: Completing a project
- **WHEN** an active project is set to `done`
- **THEN** its closed time is set

### Requirement: Updating a project
An update SHALL change only the fields it names, apply the same validation as creating, and set the updated timestamp. An update that changes nothing SHALL write nothing.

#### Scenario: Renaming
- **WHEN** a project is renamed to the name of another project, ignoring case
- **THEN** the change is rejected and the project is unchanged

### Requirement: Issues in a project
An issue SHALL belong to at most one project, which SHALL exist. An issue's project SHALL be settable and removable. A new sub-issue SHALL take its parent's project unless another project, or none, is given. Moving an issue to another project SHALL NOT move its sub-issues. A project's status SHALL NOT change the status of its issues, and the reverse.

#### Scenario: Sub-issue inherits
- **WHEN** a sub-issue is added under issue 4, which is in project `Billing migration`, without naming a project
- **THEN** the sub-issue is in `Billing migration`

#### Scenario: Missing project
- **WHEN** an issue is put in a project that does not exist
- **THEN** the change is rejected

#### Scenario: Closing a project
- **WHEN** a project with open issues is set to `done`
- **THEN** its issues are still open

### Requirement: Reading projects
The store SHALL return a project by id with its open and closed issue counts, and SHALL list projects filtered by status (default `active` and `paused`), ordered by target date with undated projects last, then by name.

#### Scenario: Default list
- **WHEN** projects are listed with no filter
- **THEN** only `active` and `paused` projects are returned
