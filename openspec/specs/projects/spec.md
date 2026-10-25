# projects Specification

## Purpose

Projects group related issues from many sources under one name and goal, such as a migration or a release, so the list can be read by what the work is for.

## Requirements

### Requirement: Creating a project
A project SHALL have a name that is a single non-empty line, trimmed, and unique ignoring case, for letters of any script. A name SHALL NOT be only digits when a project is created or renamed, since a number names a project by id. A description (markdown) and a target date (`YYYY-MM-DD`) SHALL be optional. A new project's status SHALL be `active` unless given.

#### Scenario: New project
- **WHEN** a project named `Billing migration` is created
- **THEN** it is stored with status `active` and no target date

#### Scenario: Duplicate name
- **WHEN** a project named `billing migration` is created and `Billing migration` exists
- **THEN** it is rejected

#### Scenario: Duplicate name with accents
- **WHEN** a project named `équipe` is created and `Équipe` exists
- **THEN** it is rejected

#### Scenario: Name of digits
- **WHEN** a project named `2026` is created
- **THEN** it is rejected, and a project named `Plan 2026` is accepted

### Requirement: Project statuses
A project's status SHALL be one of `active`, `paused`, `done` or `dropped`. Setting `done` or `dropped` SHALL record when it was closed; setting it back to `active` or `paused` SHALL clear that time. A project SHALL be removable only as described in Deleting a project.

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
The store SHALL return a project by id with its open and closed issue counts, open counting its `open`, `doing` and `waiting` issues and closed its `done` and `dropped` ones, and SHALL find a live or deleted project by its name ignoring case. Projects SHALL be listed through a view (see `list-query`), each with its open and closed issue counts, with the fields `status` (`is`, `is_not`, `is_any`, `is_none`, a project status), `target_on` (`before`, `after`, `before_inc`, `after_inc` and `on` a date, and `is` and `is_not` null for undated), `created_at`, `updated_at` and `closed_at` (the same operators, with a date or time) and `deleted` (`is`, true or false). The default filters SHALL be `status` `is_any` `active` and `paused`, and `deleted` `is` false. Projects SHALL be sortable by `target_on`, `name` (ignoring case), `created_at`, `updated_at`, `closed_at` and `id`; the default sort SHALL be `target_on` `asc`, which places undated projects last and orders projects with the same target date by name. `search` SHALL match text anywhere in a project's name or description, ignoring case. Ignoring case SHALL apply to letters of any script.

#### Scenario: Default list
- **WHEN** projects are listed with an empty view
- **THEN** only `active` and `paused` projects that are not deleted are returned, by target date with undated projects last, and the returned view holds the filters `status` `is_any` `active` and `paused` and `deleted` `is` false, and the sort `target_on` `asc`

#### Scenario: Every status
- **WHEN** projects are listed with `status` `is_any` `active`, `paused`, `done` and `dropped`
- **THEN** live projects of every status are returned

#### Scenario: Same target date
- **WHEN** projects `Beta` and `alpha` both target `2026-11-01` and projects are listed
- **THEN** `alpha` is returned before `Beta`

#### Scenario: Search
- **WHEN** projects are listed with the search `invoice` and project `Billing migration` has `invoice` in its description
- **THEN** `Billing migration` is returned

#### Scenario: Search with accents
- **WHEN** projects are listed with the search `ÉQUIPE` and project `Équipe Paris` exists
- **THEN** `Équipe Paris` is returned

#### Scenario: Find by name
- **WHEN** project `Billing migration` is deleted and a project is looked up by the name `BILLING MIGRATION`
- **THEN** the deleted project is returned

#### Scenario: Unknown field
- **WHEN** projects are listed with the filter `priority` `is` `high`
- **THEN** it is rejected as invalid, naming the first filter and `priority`

#### Scenario: Paged
- **WHEN** 5 projects match and page 2 is asked for with `per_page` 2
- **THEN** the third and fourth projects in sort order are returned, with total 5 and 3 pages

#### Scenario: Doing counts as open
- **WHEN** project `Launch` holds an open issue, a doing issue and a done issue
- **THEN** it is returned with 2 open issues and 1 closed

### Requirement: Deleting a project
Deleting a project SHALL mark it deleted with the time of the change and SHALL NOT change its issues, which keep the project. Restoring it SHALL clear the mark. Purging SHALL permanently remove a deleted project and remove it from every issue that had it; the issues themselves SHALL remain. Deleting a deleted project SHALL fail with `project_deleted`, and restoring or purging one that is not deleted SHALL fail with `project_not_deleted`.

#### Scenario: Issues survive a delete
- **WHEN** project `Billing migration` with open issue 4 is deleted
- **THEN** issue 4 is still open and still in `Billing migration`

#### Scenario: Purging a project
- **WHEN** deleted project `Billing migration` with issue 4 is purged
- **THEN** the project no longer exists and issue 4 exists with no project

#### Scenario: Purging a live project
- **WHEN** a project that is not deleted is purged
- **THEN** the purge fails with `project_not_deleted` and the project is unchanged

### Requirement: Deleted projects
A deleted project SHALL be left out of project listings unless the view filters on `deleted`. A view with `deleted` `is` true SHALL have no default filters, so every deleted project is listed whatever its status. Getting a deleted project by id SHALL return it with its deleted time. Updating a deleted project SHALL fail with `project_deleted`, and so SHALL putting an issue in it, naming `project_id`. A deleted project SHALL keep its name, so creating a project with the same name ignoring case SHALL fail with `project_exists`, naming `name`, until it is purged.

#### Scenario: Hidden from the list
- **WHEN** active project `Billing migration` is deleted and projects are listed with an empty view
- **THEN** it is not returned

#### Scenario: Listing deleted projects
- **WHEN** active project `Billing migration` and done project `Release` are deleted, and projects are listed with `deleted` `is` true
- **THEN** both are returned, and no live project is

#### Scenario: Moving an issue into a deleted project
- **WHEN** issue 7 is put in deleted project `Billing migration`
- **THEN** the change fails with `project_deleted` naming `project_id`, and issue 7 is unchanged

#### Scenario: Name held by a deleted project
- **WHEN** project `Billing migration` is deleted and a project named `billing migration` is created
- **THEN** it fails with `project_exists` naming `name`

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
