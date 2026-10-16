## MODIFIED Requirements

### Requirement: Reading projects
The store SHALL return a project by id with its open and closed issue counts. Projects SHALL be listed through a view (see `list-query`), each with its open and closed issue counts, with the fields `status` (`is`, `isNot`, `isAny`, `isNone`, a project status), `target_on` (`before`, `after`, `beforeInc`, `afterInc` and `on` a date, and `is` and `isNot` null for undated), `created_at`, `updated_at` and `closed_at` (the same operators, with a date or time) and `deleted` (`is`, true or false). The default filters SHALL be `status` `isAny` `active` and `paused`, and `deleted` `is` false. Projects SHALL be sortable by `target_on`, `name` (ignoring case), `created_at`, `updated_at`, `closed_at` and `id`; the default sort SHALL be `target_on` `asc`, which places undated projects last and orders projects with the same target date by name. `search` SHALL match text anywhere in a project's name or description, ignoring case.

#### Scenario: Default list
- **WHEN** projects are listed with an empty view
- **THEN** only `active` and `paused` projects that are not deleted are returned, by target date with undated projects last, and the returned view holds the filters `status` `isAny` `active` and `paused` and `deleted` `is` false, and the sort `target_on` `asc`

#### Scenario: Every status
- **WHEN** projects are listed with `status` `isAny` `active`, `paused`, `done` and `dropped`
- **THEN** live projects of every status are returned

#### Scenario: Same target date
- **WHEN** projects `Beta` and `alpha` both target `2026-11-01` and projects are listed
- **THEN** `alpha` is returned before `Beta`

#### Scenario: Search
- **WHEN** projects are listed with the search `invoice` and project `Billing migration` has `invoice` in its description
- **THEN** `Billing migration` is returned

#### Scenario: Unknown field
- **WHEN** projects are listed with the filter `priority` `is` `high`
- **THEN** it is rejected as invalid, naming the first filter and `priority`

#### Scenario: Paged
- **WHEN** 5 projects match and page 2 is asked for with `perPage` 2
- **THEN** the third and fourth projects in sort order are returned, with total 5 and 3 pages

### Requirement: Deleted projects
A deleted project SHALL be left out of project listings unless the view filters on `deleted`. A view with `deleted` `is` true SHALL have no default filters, so every deleted project is listed whatever its status. Getting a deleted project by id SHALL return it with its deleted time. Updating a deleted project, or putting an issue in it, SHALL fail with a conflict error. A deleted project SHALL keep its name, so creating a project with the same name ignoring case SHALL be rejected until it is purged.

#### Scenario: Hidden from the list
- **WHEN** active project `Billing migration` is deleted and projects are listed with an empty view
- **THEN** it is not returned

#### Scenario: Listing deleted projects
- **WHEN** active project `Billing migration` and done project `Release` are deleted, and projects are listed with `deleted` `is` true
- **THEN** both are returned, and no live project is

#### Scenario: Moving an issue into a deleted project
- **WHEN** issue 7 is put in deleted project `Billing migration`
- **THEN** the change is rejected and issue 7 is unchanged

#### Scenario: Name held by a deleted project
- **WHEN** project `Billing migration` is deleted and a project named `billing migration` is created
- **THEN** it is rejected
