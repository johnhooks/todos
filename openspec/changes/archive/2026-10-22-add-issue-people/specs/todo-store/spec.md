## MODIFIED Requirements

### Requirement: Waiting on someone
An issue SHALL wait on a set of people, given by their ids and replaced as a whole. An issue with status `waiting` SHALL wait on at least one person, and only an issue that is or becomes `waiting` SHALL be given people to wait on; anything else SHALL fail with `invalid` naming `waiting_on`. Moving an issue out of `waiting` SHALL clear who it waits on.

#### Scenario: Waiting without a name
- **WHEN** an issue is set to `waiting` without saying who it waits on, or waiting on an empty set
- **THEN** the change is rejected as `invalid` naming `waiting_on`

#### Scenario: Waiting with a name
- **WHEN** an issue is set to `waiting` on persons 3 and 5
- **THEN** its status is `waiting` and it waits on both

#### Scenario: No longer waiting
- **WHEN** an issue waiting on person 3 is set to `open`
- **THEN** it waits on no one

#### Scenario: Waiting on someone else
- **WHEN** an issue waiting on persons 3 and 5 is updated to wait on person 5
- **THEN** it is still `waiting`, and waits on person 5 alone

#### Scenario: People to wait on for an open issue
- **WHEN** an open issue is updated to wait on person 3 without being set to `waiting`
- **THEN** the change is rejected as `invalid` naming `waiting_on`

### Requirement: Owed to someone
An issue MAY be owed to a set of people, given by their ids and replaced as a whole, independent of its status. An empty set SHALL clear it. Closing an issue SHALL keep who it was owed to.

#### Scenario: Owed to a person
- **WHEN** an issue is added owed to person 3
- **THEN** it is owed to person 3

#### Scenario: Owed and waiting
- **WHEN** an issue owed to person 3 is set to `waiting` on person 5
- **THEN** it is owed to person 3 and waits on person 5

#### Scenario: Owed to and waiting on the same person
- **WHEN** an issue owed to person 3 is set to `waiting` on person 3
- **THEN** it is owed to person 3 and waits on person 3

#### Scenario: Owed to no one
- **WHEN** an issue owed to persons 3 and 5 is updated to be owed to an empty set
- **THEN** it is owed to no one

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
| `deleted` | `is` | `true` for deleted issues only, `false` for live issues only |

The defaults SHALL be `status` `is_any` `open` and `waiting`, `snoozed` `is` false and `deleted` `is` false, except that a view with `deleted` `is` true SHALL get no status or snoozed default. Issues SHALL be sortable by `priority`, `due_on`, `created_at`, `updated_at`, `closed_at`, `title` (ignoring case) and `id`. The default sort SHALL be `priority` `asc`: `urgent` first and no priority last, then by due date with undated issues after dated ones, then oldest first.

Every returned issue SHALL carry its parent id, its project, its labels, who it waits on, who it is owed to, and the number of its direct sub-issues, in total and closed.

#### Scenario: Default list
- **WHEN** issues are listed with an empty view
- **THEN** only `open` and `waiting` issues that are not snoozed or deleted are returned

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

### Requirement: Text values
Every text value the store keeps SHALL be valid UTF-8. Single-line values are an issue's title and its source; a project's name; a person's name, email, GitHub login, Linear id and Slack id; a label's name; and a write's reason and entry point. They SHALL be trimmed and SHALL NOT hold a control character (tab, DEL and the C1 range included), U+2028, U+2029, or a bidirectional embedding, override or isolate character. Multi-line values are an issue's notes, a project's description, a person's notes and private notes, and a comment's body. They SHALL keep line breaks and tabs, SHALL store `\r\n` as `\n`, and SHALL NOT hold any other control character or a bidirectional character listed above. A required value made only of whitespace and invisible formatting characters, such as a zero-width space or a byte order mark, SHALL count as empty. A value that breaks these rules SHALL be rejected as `invalid`, naming its field. The rules SHALL apply to the values a write sets; a stored value carried over unchanged SHALL NOT be checked again.

#### Scenario: Invalid UTF-8
- **WHEN** an issue is added with a title holding the bytes `FF FE`
- **THEN** it is rejected as `invalid` with field `title`, and nothing is stored

#### Scenario: Escape sequence in a title
- **WHEN** an issue is added with a title holding an ESC character
- **THEN** it is rejected as `invalid` with field `title`

#### Scenario: Tab in a single-line value
- **WHEN** a person is created with the name `Sam` followed by a tab and `Lee`
- **THEN** it is rejected as `invalid` with field `name`

#### Scenario: Source on one line
- **WHEN** an issue is added with source `acme/repo` followed by a line break and `more`
- **THEN** it is rejected as `invalid` with field `source`

#### Scenario: Right-to-left override
- **WHEN** a project is created with a name holding U+202E
- **THEN** it is rejected as `invalid` with field `name`

#### Scenario: Tabs and line breaks in notes
- **WHEN** an issue is added with notes holding a tab and `\r\n` line breaks
- **THEN** the notes are stored with the tab and with `\n` line breaks

#### Scenario: Escape sequence in a comment
- **WHEN** a comment holding an ESC character is added
- **THEN** it is rejected as `invalid` with field `body`

#### Scenario: Only invisible characters
- **WHEN** an issue is added with a title made only of U+200B
- **THEN** it is rejected as `invalid` with field `title` and a message saying the title is required

#### Scenario: Stored value carried over
- **WHEN** an issue stored before these rules has an ESC character in its title and it is marked done
- **THEN** the issue is marked done and its title is unchanged

### Requirement: Purging an issue
Purging SHALL permanently remove a deleted issue and every sub-issue below it at any depth, with their comments, links, label assignments and the people on them. Labels and people themselves SHALL remain. Purging an issue that is not deleted SHALL fail with `issue_not_deleted` and remove nothing.

#### Scenario: Purging a deleted issue
- **WHEN** deleted issue 4 with deleted sub-issue 5, two comments, a link and the label `review` is purged
- **THEN** issues 4 and 5, their comments, link and label assignments no longer exist, and the label `review` still exists

#### Scenario: Purging a live issue
- **WHEN** issue 4 is not deleted and is purged
- **THEN** the purge fails with `issue_not_deleted` and issue 4 is unchanged

## ADDED Requirements

### Requirement: People on an issue
Who an issue waits on and who it is owed to SHALL each be a set of person ids. A person given twice in one set SHALL count once, and the same person MAY be in both sets. A person a write puts on an issue in a role they did not already hold SHALL exist and SHALL NOT be deleted: an id no person has SHALL fail with `person_not_found`, and a deleted person with `person_deleted`, each naming `waiting_on` or `owed_to`, before anything changes. A deleted person already on an issue SHALL stay on it through any write that keeps them, until they are purged. An issue SHALL be returned with each set as a list of people, each with their id and name, ordered by name ignoring case, and as an empty list when no one is in it.

#### Scenario: Waiting on two people
- **WHEN** an issue is added `waiting` on persons 5 and 3, where person 3 is `Alex Kim` and person 5 is `Sam Lee`
- **THEN** it is returned waiting on `Alex Kim` (3) and then `Sam Lee` (5)

#### Scenario: Unknown person
- **WHEN** an issue is added owed to person 99 and no person has id 99
- **THEN** it fails with `person_not_found` naming `owed_to`, and nothing is stored

#### Scenario: Deleted person put on an issue
- **WHEN** person 3 is deleted and an open issue is set to `waiting` on person 3
- **THEN** it fails with `person_deleted` naming `waiting_on`, and the issue is unchanged

#### Scenario: Deleted person kept
- **WHEN** issue 4 is owed to person 3, person 3 is deleted, and issue 4 is updated to be owed to persons 3 and 5
- **THEN** the update applies, and issue 4 is owed to both

#### Scenario: Person given twice
- **WHEN** an issue is added owed to persons 3 and 3
- **THEN** it is owed to person 3 once
