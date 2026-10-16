## MODIFIED Requirements

### Requirement: Schema upgrades
Opening the store SHALL bring an older database up to the current schema without losing data. Opening a database written by a newer version SHALL fail with an error that says so and SHALL leave the file unchanged. An upgrade that cannot be applied to the data, such as two project or label names that become duplicates under the current rules, SHALL fail and leave the file unchanged.

#### Scenario: Older database
- **WHEN** a database created by an earlier version is opened
- **THEN** its schema is upgraded and its existing issues are unchanged

#### Scenario: Newer database
- **WHEN** a database whose schema version is higher than the store knows is opened
- **THEN** opening fails with an error naming both versions, and the file is not modified

#### Scenario: Names that clash under the new rules
- **WHEN** a database holding projects `Équipe` and `équipe` is upgraded to a version that folds case in any script
- **THEN** opening fails and the file is not modified

### Requirement: Reading issues
The store SHALL return a single issue by id with its parent, its project, its direct sub-issues, its labels, its links and its comments, or a not-found error.

Listing SHALL take a view (see `list-query`) and return a page of issues. `search` SHALL match its text against title and notes, ignoring case. Ignoring case SHALL apply to letters of any script, here, in the `person` and `labels` filters and in the `title` sort. The fields SHALL be:

| Field | Operators | Value |
|---|---|---|
| `status` | `is`, `isNot`, `isAny`, `isNone` | `open`, `waiting`, `done`, `dropped` |
| `priority` | `is`, `isNot`, `isAny`, `isNone` | `urgent`, `high`, `medium`, `low`, `none` |
| `project_id` | `is`, `isNot`, `isAny`, `isNone` | a project id; null with `is` or `isNot` |
| `parent_id` | `is`, `isNot`, `isAny`, `isNone` | an issue id, matching its direct sub-issues; null with `is` or `isNot` |
| `labels` | `isAny`, `isAll`, `isNone` | label names, matched ignoring case |
| `person` | `is` | a name, matched ignoring case against who it waits on or who it is owed to |
| `link` | `is` | a ref, or anything a ref is parsed from, matching issues with a link to it |
| `due_on` | `is`, `isNot` with null; `before`, `after`, `beforeInc`, `afterInc`, `on` | a date |
| `created_at`, `updated_at`, `closed_at` | `is`, `isNot` with null; `before`, `after`, `beforeInc`, `afterInc`, `on` | a date or time |
| `snoozed` | `is`, `isAny` | `true` for issues snoozed past today, `false` for the rest |
| `deleted` | `is` | `true` for deleted issues only, `false` for live issues only |

The defaults SHALL be `status` `isAny` `open` and `waiting`, `snoozed` `is` false and `deleted` `is` false, except that a view with `deleted` `is` true SHALL get no status or snoozed default. Issues SHALL be sortable by `priority`, `due_on`, `created_at`, `updated_at`, `closed_at`, `title` (ignoring case) and `id`. The default sort SHALL be `priority` `asc`: `urgent` first and no priority last, then by due date with undated issues after dated ones, then oldest first.

Every returned issue SHALL carry its parent id, its project, its labels, and the number of its direct sub-issues, in total and closed.

#### Scenario: Default list
- **WHEN** issues are listed with an empty view
- **THEN** only `open` and `waiting` issues that are not snoozed or deleted are returned

#### Scenario: Text filter
- **WHEN** issues are listed with the search `rebase`
- **THEN** issues whose title or notes contain `Rebase` or `rebase` are returned, and no others

#### Scenario: Due filter
- **WHEN** issues are listed with `due_on` `beforeInc` `2026-10-20`
- **THEN** only issues with a due date on or before that day are returned

#### Scenario: Person filter
- **WHEN** issues are listed with `person` `is` `qa`
- **THEN** issues waiting on `QA` and issues owed to `QA` are returned

#### Scenario: Accented text
- **WHEN** issue 4 is titled `Café meeting` and owed to `Zoë`, and issues are listed with the search `CAFÉ`, or with `person` `is` `ZOË`
- **THEN** issue 4 is returned

#### Scenario: Already tracked
- **WHEN** open issue 4 links to the pull request `acme/repo#12` and issues are listed with `link` `is` `acme/repo#12`
- **THEN** issue 4 is returned, and no issue without that link is

#### Scenario: Done today
- **WHEN** issues are listed with `status` `is` `done` and `closed_at` `on` today's date
- **THEN** every issue set to `done` today is returned

#### Scenario: Sub-issues of one issue
- **WHEN** issues are listed with `parent_id` `is` 4
- **THEN** only the direct sub-issues of issue 4 that match the other filters are returned

#### Scenario: Top level only
- **WHEN** issues are listed with `parent_id` `is` null
- **THEN** only issues without a parent are returned

#### Scenario: No priority
- **WHEN** issues are listed with `priority` `is` `none`
- **THEN** only issues without a priority are returned

#### Scenario: Labels
- **WHEN** issue 4 has labels `review` and `billing`, issue 7 has `review`, and issues are listed with `labels` `isAll` `review` and `billing`
- **THEN** issue 4 is returned and issue 7 is not; with `isAny` both are returned

#### Scenario: Labels in another case
- **WHEN** issue 4 has the label `Über` and issues are listed with `labels` `isAny` `über`
- **THEN** issue 4 is returned

#### Scenario: Snoozed included
- **WHEN** issues are listed with `snoozed` `isAny` true and false
- **THEN** open and waiting issues are returned whether or not they are snoozed

#### Scenario: Deleted issues
- **WHEN** a done issue and a snoozed open issue are deleted and issues are listed with `deleted` `is` true
- **THEN** both are returned

#### Scenario: Sub-issue progress
- **WHEN** issue 4 has nine sub-issues, three of them done and one dropped
- **THEN** issue 4 is returned with 9 sub-issues, 4 of them closed

#### Scenario: Ordering
- **WHEN** a low priority issue due tomorrow, an urgent undated issue, and an undated issue with no priority exist
- **THEN** they are listed urgent, then low, then no priority

#### Scenario: Recently changed
- **WHEN** issue 7 is edited after issue 4 and issues are listed sorted by `updated_at` `desc`
- **THEN** issue 7 is listed before issue 4
