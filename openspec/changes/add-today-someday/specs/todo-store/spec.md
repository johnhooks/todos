## ADDED Requirements

### Requirement: Today
An open or waiting issue MAY be picked for today. Picking SHALL record the local calendar date of the machine as the day it was picked, and picking an issue already picked SHALL keep the day it was first picked. A pick SHALL stay, from one day to the next, until the issue is unpicked, set aside for Someday, snoozed or closed. Picking a closed issue SHALL be rejected as `invalid` naming `today`. An issue SHALL be in Today when it is picked, when it is due on or before today, or when it is snoozed until today, judged by the local calendar date of the machine.

#### Scenario: Picking an issue
- **WHEN** open issue 4 is picked for today on 2026-10-23
- **THEN** it is in Today, picked on `2026-10-23`

#### Scenario: Carried over
- **WHEN** issue 4 is picked on 2026-10-23 and issues in Today are listed on 2026-10-26
- **THEN** issue 4 is returned, still picked on `2026-10-23`

#### Scenario: Picked again
- **WHEN** issue 4, picked on 2026-10-23, is picked again on 2026-10-26
- **THEN** it is still picked on `2026-10-23`

#### Scenario: Unpicking
- **WHEN** picked issue 4 is unpicked
- **THEN** it is not picked, and it is in Today only if it is due on or before today or snoozed until today

#### Scenario: Due and overdue
- **WHEN** issue 4 is due today, issue 5 was due yesterday, issue 6 is due tomorrow, and none is picked
- **THEN** issues 4 and 5 are in Today and issue 6 is not

#### Scenario: Snooze ending today
- **WHEN** issue 4 is snoozed until today
- **THEN** it is in Today today, and not tomorrow unless it is picked or due

#### Scenario: Picking a closed issue
- **WHEN** done issue 4 is picked for today
- **THEN** the change is rejected as `invalid` naming `today`

### Requirement: Someday
An open or waiting issue MAY be set aside for Someday: kept with no date, and left out of lists until it is brought back, unless the list asks for Someday issues. Setting an issue aside SHALL record the local calendar date of the machine as the day it was set aside, and setting aside an issue already set aside SHALL keep that day. Bringing it back SHALL clear the mark. Setting aside a closed issue SHALL be rejected as `invalid` naming `someday`.

#### Scenario: Set aside
- **WHEN** open issue 4 is set aside for Someday and issues are listed with an empty view
- **THEN** issue 4 is not returned

#### Scenario: Asking for Someday
- **WHEN** issues are listed with `someday` `is` true
- **THEN** open and waiting issues set aside for Someday are returned, and no others

#### Scenario: Brought back
- **WHEN** issue 4, set aside for Someday, is brought back and issues are listed with an empty view
- **THEN** issue 4 is returned

#### Scenario: Setting aside a closed issue
- **WHEN** dropped issue 4 is set aside for Someday
- **THEN** the change is rejected as `invalid` naming `someday`

### Requirement: When an issue is for
Picking for today, setting aside for Someday and snoozing SHALL each clear the other two, so an issue is at most one of picked, set aside and snoozed. A write that does more than one of them SHALL be rejected as `invalid` before anything changes, naming `today` when it picks the issue and `someday` otherwise.

#### Scenario: Picking a snoozed issue
- **WHEN** issue 4 is snoozed until next week and is picked for today
- **THEN** it is picked and no longer snoozed

#### Scenario: Setting aside a picked issue
- **WHEN** picked issue 4 is set aside for Someday
- **THEN** it is set aside and no longer picked

#### Scenario: Snoozing a picked issue
- **WHEN** picked issue 4 is snoozed until next week
- **THEN** it is snoozed and no longer picked

#### Scenario: Snoozing an issue set aside
- **WHEN** issue 4, set aside for Someday, is snoozed until next week
- **THEN** it is snoozed and no longer set aside

#### Scenario: Picking and snoozing at once
- **WHEN** issue 4 is picked for today and snoozed until next week in one write
- **THEN** the change is rejected as `invalid` naming `today`, and issue 4 is unchanged

#### Scenario: Setting aside and snoozing at once
- **WHEN** issue 4 is set aside for Someday and snoozed until next week in one write
- **THEN** the change is rejected as `invalid` naming `someday`, and issue 4 is unchanged

## MODIFIED Requirements

### Requirement: Closing and reopening
Setting an issue to `done` or `dropped` SHALL record when it was closed and SHALL clear any snooze, pick for today and Someday mark. Setting a closed issue back to `open` or `waiting` SHALL clear the closed time, and SHALL NOT bring back a pick or a Someday mark. Moving between `done` and `dropped` SHALL keep the original closed time.

#### Scenario: Done
- **WHEN** an open issue is set to `done`
- **THEN** its closed time is set to the time of the change

#### Scenario: Reopened
- **WHEN** a done issue is set to `open`
- **THEN** it has no closed time

#### Scenario: Closing a snoozed issue
- **WHEN** an issue snoozed until next week is set to `done`
- **THEN** it is no longer snoozed

#### Scenario: Closing a picked issue
- **WHEN** an issue picked for today is set to `done`, then set back to `open`
- **THEN** it is not picked

### Requirement: Reading issues
The store SHALL return a single issue by id with its parent, its project, its direct sub-issues, its labels, its links and its comments, or a not-found error.

Listing SHALL take a view (see `list-query`) and return a page of issues. `search` SHALL match its text against title and notes, ignoring case. Ignoring case SHALL apply to letters of any script, here, in the `labels` filter and in the `title` sort. The fields SHALL be:

| Field | Operators | Value |
|---|---|---|
| `status` | `is`, `is_not`, `is_any`, `is_none` | `open`, `waiting`, `done`, `dropped` |
| `priority` | `is`, `is_not`, `is_any`, `is_none` | `urgent`, `high`, `medium`, `low`, `none` |
| `project_id` | `is`, `is_not`, `is_any`, `is_none` | a project id; null with `is` or `is_not` |
| `parent_id` | `is`, `is_not`, `is_any`, `is_none` | an issue id, matching its direct sub-issues; null with `is` or `is_not` |
| `labels` | `is_any`, `is_all`, `is_none` | label names, matched ignoring case |
| `person` | `is` | a person id, matching issues that wait on them or are owed to them |
| `link` | `is` | a ref, or anything a ref is parsed from, matching issues with a link to it |
| `due_on` | `is`, `is_not` with null; `before`, `after`, `before_inc`, `after_inc`, `on` | a date |
| `created_at`, `updated_at`, `closed_at` | `is`, `is_not` with null; `before`, `after`, `before_inc`, `after_inc`, `on` | a date or time |
| `snoozed` | `is`, `is_any` | `true` for issues snoozed past today, `false` for the rest |
| `today` | `is` | `true` for issues in Today, `false` for the rest |
| `someday` | `is`, `is_any` | `true` for issues set aside for Someday, `false` for the rest |
| `deleted` | `is` | `true` for deleted issues only, `false` for live issues only |

The defaults SHALL be `status` `is_any` `open` and `waiting`, `snoozed` `is` false, `someday` `is` false and `deleted` `is` false, except that a view with `deleted` `is` true SHALL get no status, snoozed or someday default. Issues SHALL be sortable by `priority`, `due_on`, `created_at`, `updated_at`, `closed_at`, `title` (ignoring case) and `id`. The default sort SHALL be `priority` `asc`: `urgent` first and no priority last, then by due date with undated issues after dated ones, then oldest first.

Every returned issue SHALL carry its parent id, its project, its labels, who it waits on, who it is owed to, the day it was picked for today and the day it was set aside for Someday when set, and the number of its direct sub-issues, in total and closed.

#### Scenario: Default list
- **WHEN** issues are listed with an empty view
- **THEN** only `open` and `waiting` issues that are not snoozed, set aside for Someday or deleted are returned

#### Scenario: Text filter
- **WHEN** issues are listed with the search `rebase`
- **THEN** issues whose title or notes contain `Rebase` or `rebase` are returned, and no others

#### Scenario: Due filter
- **WHEN** issues are listed with `due_on` `before_inc` `2026-10-20`
- **THEN** only issues with a due date on or before that day are returned

#### Scenario: Person filter
- **WHEN** issues are listed with `person` `is` 3
- **THEN** issues waiting on person 3 and issues owed to person 3 are returned, and no others

#### Scenario: Accented text
- **WHEN** issue 4 is titled `Café meeting` and issues are listed with the search `CAFÉ`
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
- **WHEN** issue 4 has labels `review` and `billing`, issue 7 has `review`, and issues are listed with `labels` `is_all` `review` and `billing`
- **THEN** issue 4 is returned and issue 7 is not; with `is_any` both are returned

#### Scenario: Labels in another case
- **WHEN** issue 4 has the label `Über` and issues are listed with `labels` `is_any` `über`
- **THEN** issue 4 is returned

#### Scenario: Snoozed included
- **WHEN** issues are listed with `snoozed` `is_any` true and false
- **THEN** open and waiting issues are returned whether or not they are snoozed

#### Scenario: Today's list
- **WHEN** issues are listed with `today` `is` true, and open issue 4 is picked, open issue 5 is due yesterday, done issue 6 was picked before it closed, and open issue 7 is neither picked nor due
- **THEN** issues 4 and 5 are returned, and not 6 or 7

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
