## MODIFIED Requirements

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
