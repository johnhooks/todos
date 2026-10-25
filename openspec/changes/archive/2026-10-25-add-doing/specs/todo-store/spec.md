## ADDED Requirements

### Requirement: Doing
An issue SHALL be `doing` while it is being worked on. Setting an issue `doing`, when it is added or updated, SHALL pick it for today as Today describes, keeping the day it was first picked, and SHALL clear any snooze. A doing issue SHALL NOT be unpicked or snoozed: either SHALL be rejected as `invalid`, naming `today` or `snoozed_until`, and leave the issue unchanged, so stopping it means setting another status first. Setting a doing issue to `open` or `waiting` SHALL keep its pick; setting it to `done` or `dropped` SHALL clear the pick, as closing does.

The store SHALL read an issue's time doing from history. A stretch SHALL run while the issue is `doing` and not deleted: it SHALL begin with a change that sets the issue's status to `doing`, and end with the next change that sets it to any other status, or with the issue's delete. Restoring an issue that is still `doing` SHALL begin another stretch. An issue read alone SHALL carry when its current stretch began, if it is doing, and its time doing in all: the length of every finished stretch, and of the current one up to the time of the read.

#### Scenario: Starting picks it
- **WHEN** open issue 4, not picked, is set to `doing` on 2026-10-23
- **THEN** it is `doing` and in Today, picked on `2026-10-23`

#### Scenario: Starting keeps the first pick
- **WHEN** issue 4, picked on 2026-10-21, is set to `doing` on 2026-10-23
- **THEN** it is still picked on `2026-10-21`

#### Scenario: Starting a snoozed issue
- **WHEN** issue 4, snoozed until next week, is set to `doing`
- **THEN** it is `doing`, picked for today and no longer snoozed

#### Scenario: Unpicking a doing issue
- **WHEN** doing issue 4 is unpicked
- **THEN** the change is rejected as `invalid` naming `today`, and issue 4 is still `doing` and picked

#### Scenario: Snoozing a doing issue
- **WHEN** doing issue 4 is snoozed until next week
- **THEN** the change is rejected as `invalid` naming `snoozed_until`, and issue 4 is unchanged

#### Scenario: Pausing
- **WHEN** doing issue 4 is set to `open`
- **THEN** it is `open` and still picked

#### Scenario: Time over several stretches
- **WHEN** issue 4 is set to `doing` at 09:00, `open` at 10:30, `doing` at 14:00 and `done` at 14:45, and is then read
- **THEN** it carries no current stretch and 2 hours 15 minutes doing in all

#### Scenario: Doing now
- **WHEN** issue 4 was `doing` for 30 minutes yesterday, is set to `doing` again at 09:00, and is read at 10:00
- **THEN** it carries a current stretch begun at 09:00 and 1 hour 30 minutes doing in all

#### Scenario: Added as doing
- **WHEN** an issue is added as `doing` at 09:00 and read at 09:20
- **THEN** it carries a current stretch begun at 09:00 and 20 minutes doing in all

#### Scenario: Deleted while doing
- **WHEN** issue 4 is added as `doing` at 09:00, deleted at 10:00 and read at 12:00, then restored at 12:00 and read at 12:30
- **THEN** it first carries no current stretch and 1 hour doing in all, then a current stretch begun at 12:00 and 1 hour 30 minutes in all

#### Scenario: Never doing
- **WHEN** an issue that has never been `doing` is read
- **THEN** it carries no current stretch and no time doing

## MODIFIED Requirements

### Requirement: Schema upgrades
Opening the store SHALL bring an older database up to the current schema without losing data. Opening a database written by a newer version SHALL fail with `upgrade_needed` and a message that says so, and SHALL leave the file unchanged. An upgrade that cannot be applied to the data, such as two project or label names that become duplicates under the current rules, SHALL fail and leave the file unchanged. An upgrade SHALL keep every record's id, and SHALL NOT let an id already given, to a record since purged too, be given again.

#### Scenario: Older database
- **WHEN** a database created by an earlier version is opened
- **THEN** its schema is upgraded and its existing issues are unchanged

#### Scenario: Newer database
- **WHEN** a database whose schema version is higher than the store knows is opened
- **THEN** opening fails with `upgrade_needed` and a message naming both versions, and the file is not modified

#### Scenario: Names that clash under the new rules
- **WHEN** a database holding projects `Équipe` and `équipe` is upgraded to a version that folds case in any script
- **THEN** opening fails and the file is not modified

#### Scenario: Ids kept
- **WHEN** a database whose newest issue was purged is upgraded, and an issue is then added
- **THEN** every issue keeps its id, and the new issue does not get the purged issue's id

### Requirement: Statuses
An issue's status SHALL be one of `open`, `doing`, `waiting`, `done` or `dropped`. Any other value SHALL be rejected. An issue being worked on SHALL be `doing`, as Doing describes. An issue that no longer matters SHALL be `dropped`; deleting is for issues that should not have existed, and is covered by Deleting an issue.

#### Scenario: Unknown status
- **WHEN** an issue is added or updated with status `blocked`
- **THEN** the change is rejected and the issue is unchanged

### Requirement: Closing and reopening
Setting an issue to `done` or `dropped` SHALL record when it was closed and SHALL clear any snooze and any pick for today. Setting a closed issue back to `open`, `doing` or `waiting` SHALL clear the closed time, and SHALL NOT bring back its earlier pick; setting it to `doing` picks it anew, as Doing describes. Moving between `done` and `dropped` SHALL keep the original closed time.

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

### Requirement: Snoozing
An open or waiting issue MAY be snoozed until a date. A snoozed issue SHALL be left out of lists until that date, judged by the local calendar date of the machine, unless the list asks for snoozed issues. On or after that date it SHALL be listed again without any change to the issue. Snoozing a closed issue SHALL be rejected, and snoozing a doing issue SHALL be rejected as Doing describes.

#### Scenario: Hidden while snoozed
- **WHEN** an issue is snoozed until tomorrow and issues are listed today
- **THEN** it is not returned

#### Scenario: Back on the date
- **WHEN** an issue snoozed until today is listed today
- **THEN** it is returned

#### Scenario: Asking for snoozed issues
- **WHEN** issues are listed with snoozed issues included
- **THEN** an issue snoozed until next week is returned

#### Scenario: Snoozing a closed issue
- **WHEN** a done issue is snoozed
- **THEN** the change is rejected

### Requirement: Today
An open, doing or waiting issue MAY be picked for today, and a doing issue SHALL be, as Doing describes. Picking SHALL record the local calendar date of the machine as the day it was picked, and picking an issue already picked SHALL keep the day it was first picked. A pick SHALL stay, from one day to the next, until the issue is unpicked, snoozed or closed; a doing issue SHALL NOT be unpicked or snoozed. Picking and snoozing SHALL each clear the other, and a write that does both SHALL be rejected as `invalid` naming `today` before anything changes. Picking a closed issue SHALL be rejected as `invalid` naming `today`. An issue SHALL be in Today when it is picked, and in no other way: a due date or a snooze SHALL NOT put it there.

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
- **THEN** it is no longer in Today

#### Scenario: Due today is not picked
- **WHEN** issue 4 is due today and not picked
- **THEN** it is not in Today

#### Scenario: Picking a snoozed issue
- **WHEN** issue 4 is snoozed until next week and is picked for today
- **THEN** it is picked and no longer snoozed

#### Scenario: Snoozing a picked issue
- **WHEN** picked issue 4 is snoozed until next week
- **THEN** it is snoozed and no longer picked

#### Scenario: Picking and snoozing at once
- **WHEN** issue 4 is picked for today and snoozed until next week in one write
- **THEN** the change is rejected as `invalid` naming `today`, and issue 4 is unchanged

#### Scenario: Picking a closed issue
- **WHEN** done issue 4 is picked for today
- **THEN** the change is rejected as `invalid` naming `today`

### Requirement: Reading issues
The store SHALL return a single issue by id with its parent, its project, its direct sub-issues, its labels, its links, its comments and its time doing, as Doing describes, or a not-found error.

Listing SHALL take a view (see `list-query`) and return a page of issues. `search` SHALL match its text against title and notes, ignoring case. Ignoring case SHALL apply to letters of any script, here, in the `labels` filter and in the `title` sort. The fields SHALL be:

| Field | Operators | Value |
|---|---|---|
| `status` | `is`, `is_not`, `is_any`, `is_none` | `open`, `doing`, `waiting`, `done`, `dropped` |
| `priority` | `is`, `is_not`, `is_any`, `is_none` | `urgent`, `high`, `medium`, `low`, `none` |
| `project_id` | `is`, `is_not`, `is_any`, `is_none` | a project id; null with `is` or `is_not` |
| `parent_id` | `is`, `is_not`, `is_any`, `is_none` | an issue id, matching its direct sub-issues; null with `is` or `is_not` |
| `labels` | `is_any`, `is_all`, `is_none` | label names, matched ignoring case |
| `person` | `is` | a person id, matching issues that wait on them or are owed to them |
| `link` | `is` | a ref, or anything a ref is parsed from, matching issues with a link to it |
| `due_on` | `is`, `is_not` with null; `before`, `after`, `before_inc`, `after_inc`, `on` | a date |
| `created_at`, `updated_at`, `closed_at` | `is`, `is_not` with null; `before`, `after`, `before_inc`, `after_inc`, `on` | a date or time |
| `snoozed` | `is`, `is_any` | `true` for issues snoozed past today, `false` for the rest |
| `today` | `is` | `true` for issues picked for today, `false` for the rest |
| `deleted` | `is` | `true` for deleted issues only, `false` for live issues only |

The defaults SHALL be `status` `is_any` `open`, `doing` and `waiting`, `snoozed` `is` false and `deleted` `is` false, except that a view with `deleted` `is` true SHALL get no status or snoozed default. Issues SHALL be sortable by `priority`, `due_on`, `created_at`, `updated_at`, `closed_at`, `title` (ignoring case) and `id`. The default sort SHALL be `priority` `asc`: `urgent` first and no priority last, then by due date with undated issues after dated ones, then oldest first.

Every returned issue SHALL carry its parent id, its project, its labels, who it waits on, who it is owed to, the day it was picked for today when it is, and the number of its direct sub-issues, in total and closed.

#### Scenario: Default list
- **WHEN** issues are listed with an empty view
- **THEN** only `open`, `doing` and `waiting` issues that are not snoozed or deleted are returned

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
- **THEN** open, doing and waiting issues are returned whether or not they are snoozed

#### Scenario: Today's list
- **WHEN** issues are listed with `today` `is` true, and open issue 4 is picked, open issue 5 is due today, and open issue 6 is neither
- **THEN** issue 4 is returned, and not 5 or 6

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
