# todo-store Specification

## Purpose

The todo store holds the list: each issue, its sub-issues, its status, priority and people, the rules between them, and the comments added to it over time. Every interface (CLI, MCP, web page) reads and writes through it, so the rules hold the same way everywhere.

## Requirements

### Requirement: Database location
The store SHALL keep its data in one SQLite file. The file SHALL be `~/.local/share/todos/todos.db` unless the `TODOS_DB` environment variable names another path. Opening the store SHALL create the file and any missing parent directories.

#### Scenario: Default location
- **WHEN** the store is opened and `TODOS_DB` is not set
- **THEN** it uses `~/.local/share/todos/todos.db`, creating the directory and file if they do not exist

#### Scenario: Overridden location
- **WHEN** the store is opened with `TODOS_DB=/tmp/x/test.db`
- **THEN** it uses `/tmp/x/test.db` and does not touch the default location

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

### Requirement: Adding an issue
An issue SHALL have a title that is a single non-empty line. Leading and trailing whitespace SHALL be trimmed. Every other field SHALL be optional. A new issue's status SHALL be `open`, or `waiting` when it is added with people to wait on, and its priority none, unless given. Adding SHALL return the issue with its id and its created and updated timestamps.

#### Scenario: Minimal issue
- **WHEN** an issue is added with the title `Reply on ABC-123`
- **THEN** it is stored with status `open`, no priority, no notes, no due date, and equal created and updated timestamps

#### Scenario: Empty title
- **WHEN** an issue is added with a title that is empty or only whitespace
- **THEN** it is rejected and nothing is stored

#### Scenario: Multi-line title
- **WHEN** an issue is added with a title containing a line break
- **THEN** it is rejected and nothing is stored

#### Scenario: Source recorded
- **WHEN** an issue is added with source `acme/repo`
- **THEN** the stored issue's source is `acme/repo`

### Requirement: Statuses
An issue's status SHALL be one of `open`, `doing`, `waiting`, `someday`, `done` or `dropped`. Any other value SHALL be rejected. An issue being worked on SHALL be `doing`, as Doing describes. An issue that no longer matters SHALL be `dropped`; deleting is for issues that should not have existed, and is covered by Deleting an issue.

Someday SHALL mean a possibility without a current commitment, as Someday describes. It SHALL be unfinished, not closed.

#### Scenario: Unknown status
- **WHEN** an issue is added or updated with status `blocked`
- **THEN** the change is rejected and the issue is unchanged

### Requirement: Priority
An issue's priority SHALL be one of `urgent`, `high`, `medium`, `low`, or none. Any other value SHALL be rejected. Priority SHALL be removable.

#### Scenario: Setting priority
- **WHEN** an issue is set to priority `high`
- **THEN** its priority is `high`

#### Scenario: Unknown priority
- **WHEN** an issue is set to priority `critical`
- **THEN** the change is rejected

### Requirement: Waiting on someone
An issue SHALL wait on a set of people, given by their ids and replaced as a whole. An issue with status `waiting` SHALL wait on at least one person, and only an issue that is or becomes `waiting` SHALL be given people to wait on; anything else SHALL fail with `invalid` naming `waiting_on`. An issue added with people to wait on and no status SHALL be added as `waiting`. Moving an issue out of `waiting` SHALL clear who it waits on.

#### Scenario: Waiting without a name
- **WHEN** an issue is set to `waiting` without saying who it waits on, or waiting on an empty set
- **THEN** the change is rejected as `invalid` naming `waiting_on`

#### Scenario: Waiting with a name
- **WHEN** an issue is set to `waiting` on persons 3 and 5
- **THEN** its status is `waiting` and it waits on both

#### Scenario: Waiting without a status
- **WHEN** an issue is added waiting on person 3, with no status
- **THEN** it is added as `waiting` on person 3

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

### Requirement: Closing and reopening
Setting an issue to `done` or `dropped` SHALL record when it was closed and SHALL clear any snooze and any pick for today. Setting a closed issue back to `open`, `doing`, `waiting` or `someday` SHALL clear the closed time, and SHALL NOT bring back its earlier pick; setting it to `doing` picks it anew, as Doing describes. Moving between `done` and `dropped` SHALL keep the original closed time.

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

### Requirement: Dates
Due dates and snooze dates SHALL be calendar dates in `YYYY-MM-DD` form, with no time of day. An invalid date SHALL be rejected. Either date SHALL be removable.

#### Scenario: Invalid date
- **WHEN** an issue is given the due date `2026-02-30`
- **THEN** the change is rejected

#### Scenario: Removing a due date
- **WHEN** an issue's due date is cleared
- **THEN** it has no due date

### Requirement: Snoozing
An open or waiting issue MAY be snoozed until a date. A snoozed issue SHALL be left out of lists until that date, judged by the local calendar date of the machine, unless the list asks for snoozed issues. On or after that date it SHALL be listed again without any change to the issue. Snoozing a closed issue SHALL be rejected, and snoozing a doing issue SHALL be rejected as Doing describes.

Snoozing an issue whose resulting status is `someday` SHALL be rejected as `invalid` naming `snoozed_until`.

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

### Requirement: Sub-issues
An issue MAY have one parent issue, given when it is added or changed later. Sub-issues SHALL be allowed to any depth. A parent that does not exist SHALL be rejected, and so SHALL a parent that would make an issue its own ancestor. Removing the parent SHALL make the issue top level. A status change on a parent SHALL NOT change its sub-issues, and a status change on a sub-issue SHALL NOT change its parent.

#### Scenario: Adding a sub-issue
- **WHEN** an issue is added with parent 4
- **THEN** it is stored as a sub-issue of issue 4

#### Scenario: Missing parent
- **WHEN** an issue is added with parent 999 and no such issue exists
- **THEN** it is rejected and nothing is stored

#### Scenario: Cycle
- **WHEN** issue 4 has sub-issue 5, which has sub-issue 6, and issue 4 is given parent 6
- **THEN** the change is rejected and issue 4 is unchanged

#### Scenario: Own parent
- **WHEN** issue 4 is given parent 4
- **THEN** the change is rejected

#### Scenario: Back to top level
- **WHEN** sub-issue 5's parent is removed
- **THEN** issue 5 is top level

#### Scenario: Closing a parent
- **WHEN** issue 4 has three open sub-issues and issue 4 is set to `done`
- **THEN** issue 4 is done and its three sub-issues are still open

#### Scenario: Finishing every sub-issue
- **WHEN** the last open sub-issue of issue 4 is set to `done`
- **THEN** issue 4 keeps its status

### Requirement: Updating an issue
An update SHALL change only the fields it names and SHALL set the updated timestamp. The same validation as adding SHALL apply. An update MAY carry a comment, which SHALL be checked as any comment is and stored in the same write as the field changes, so both are stored or neither is; a stale or rejected update SHALL store no comment. An update that changes no field and carries no comment SHALL write nothing. An update that changes no field but carries a comment SHALL add the comment as a comment added on its own and change no field. Updating an issue that does not exist SHALL fail with a not-found error.

#### Scenario: Partial update
- **WHEN** only the notes of an issue are updated
- **THEN** the notes change, the title, status and due date are unchanged, and the updated timestamp moves forward

#### Scenario: Missing issue
- **WHEN** issue 999 is updated and no such issue exists
- **THEN** the update fails with a not-found error

#### Scenario: Update with a comment
- **WHEN** open issue 4 is set to `waiting` with the comment `Merged; QA runs the test plan next`
- **THEN** issue 4 is waiting and has that comment, and one changeset holds both the status change and the comment

#### Scenario: Stale update with a comment
- **WHEN** an update to issue 4 carries a comment and a revision issue 4 no longer has
- **THEN** it fails as `issue_stale`, and issue 4 has neither the change nor the comment

#### Scenario: Comment with no field change
- **WHEN** an update to issue 4 carries a comment and sets only fields to the values they already hold
- **THEN** issue 4 has the comment with no attached change, and its fields are unchanged

### Requirement: Comments
A comment SHALL be non-empty markdown text added to an existing issue, stored with the time it was added. A comment SHALL NOT change the issue's notes or any other field of the issue. Adding a comment SHALL set the issue's updated timestamp. A comment SHALL change only as described in Editing a comment, and SHALL be removable only as described in Deleting a comment.

A comment added by an update that changed the issue's fields SHALL be attached to that change; any other comment SHALL be free. Reading an issue SHALL return its comments oldest first, each with the time it was added, the time of its last edit or none, the entry point of the write that added it, empty when that write gave none, and, when attached, the reason of that write and the issue fields it changed, each with its old and new value. A deleted and restored comment SHALL keep its entry point and attachment.

#### Scenario: Adding a comment
- **WHEN** the comment `PM wants the existing checkout flow` is added to issue 4
- **THEN** issue 4 has that comment with its time, and its notes are unchanged

#### Scenario: Empty comment
- **WHEN** an empty comment is added
- **THEN** it is rejected

#### Scenario: Free and attached comments read together
- **WHEN** issue 4 gets a comment through entry point `cli`, then is set to `done` with reason `shipped` and a comment through entry point `mcp:~/Projects/acme`
- **THEN** reading issue 4 returns both comments oldest first; the first has entry point `cli` and no attached change, and the second has entry point `mcp:~/Projects/acme`, reason `shipped` and a status change from `open` to `done`

### Requirement: Reading issues
The store SHALL return a single issue by id with its parent, its project, its direct sub-issues, its labels, its links, its comments and its time doing, as Doing describes, or a not-found error.

Listing SHALL take a view (see `list-query`) and return a page of issues. `search` SHALL match its text against title and notes, ignoring case. Ignoring case SHALL apply to letters of any script, here, in the `labels` filter and in the `title` sort. The fields SHALL be:

| Field | Operators | Value |
|---|---|---|
| `status` | `is`, `is_not`, `is_any`, `is_none` | `open`, `doing`, `waiting`, `someday`, `done`, `dropped` |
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

Someday SHALL be excluded from default lists, including lists filtered only by project, person or link. Explicit status filters and all-status reads SHALL support someday. Deleted-only listings SHALL include deleted someday issues unless another filter excludes them. Someday sub-issues SHALL remain visible in full parent reads and total sub-issue counts, but SHALL NOT count as closed.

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

#### Scenario: Someday requires an explicit status selection
- **WHEN** a live someday issue and an open issue exist and issues are listed first with defaults, then with status `is` `someday`
- **THEN** only the open issue is in the default list and only the someday issue is in the explicit someday list

### Requirement: Errors
Every failed operation SHALL report a code from `errors` and a message safe to show a user. An error about one input SHALL name it in `field`. An `internal` error's message SHALL NOT include database details, SQL, file paths or values; those SHALL be available to the caller for logging only.

#### Scenario: Invalid input
- **WHEN** an issue is added with an empty title
- **THEN** the error has code `invalid`, field `title`, and a message saying the title is required

#### Scenario: Missing record
- **WHEN** issue 999 is read and does not exist
- **THEN** the error has code `issue_not_found` and a message naming issue 999

#### Scenario: Internal failure
- **WHEN** the database file cannot be written during an update
- **THEN** the error has code `internal` and a generic message, and the detail, including the cause, is available for logging

### Requirement: Timestamps
All timestamps SHALL be stored in UTC with second precision.

#### Scenario: Stored in UTC
- **WHEN** an issue is added on a machine set to a non-UTC zone
- **THEN** its created timestamp is stored in UTC

### Requirement: Deleting an issue
Deleting an issue SHALL mark it deleted with the time of the change and SHALL keep all of its data. Deleting SHALL also mark deleted, with the same time, every sub-issue below it at any depth that is not already deleted. Deleting an issue that is already deleted SHALL fail with `issue_deleted`. Deleting an issue that does not exist SHALL fail with `issue_not_found`.

#### Scenario: Deleting a sub-tree
- **WHEN** issue 4 has sub-issue 5, which has sub-issue 6, and issue 4 is deleted
- **THEN** issues 4, 5 and 6 are deleted with the same time, and their titles, comments, links and labels are still stored

#### Scenario: Deleting twice
- **WHEN** issue 4 is deleted and then deleted again
- **THEN** the second delete fails with `issue_deleted` and the deleted time is unchanged

### Requirement: Restoring an issue
Restoring a deleted issue SHALL clear its deleted mark and SHALL clear it on every sub-issue that was deleted at the same time as it. Sub-issues deleted at another time SHALL stay deleted. Restoring an issue whose parent is deleted SHALL fail with `issue_deleted`, naming `parent_id`. Restoring an issue that is not deleted SHALL fail with `issue_not_deleted`.

#### Scenario: Restoring a sub-tree
- **WHEN** issue 4 with sub-issues 5 and 6 is deleted and then restored
- **THEN** issues 4, 5 and 6 are no longer deleted and every other field is as it was before the delete

#### Scenario: Sub-issue deleted earlier
- **WHEN** sub-issue 5 is deleted, then its parent issue 4 is deleted, then issue 4 is restored
- **THEN** issue 4 is restored and issue 5 stays deleted

#### Scenario: Parent still deleted
- **WHEN** issue 4 and its sub-issue 5 are deleted and issue 5 is restored
- **THEN** the restore fails with `issue_deleted` naming `parent_id`, and issue 5 stays deleted

#### Scenario: Restoring a live issue
- **WHEN** issue 4 is not deleted and is restored
- **THEN** the restore fails with `issue_not_deleted` and issue 4 is unchanged

### Requirement: Purging an issue
Purging SHALL permanently remove a deleted issue and every sub-issue below it at any depth, with their comments, links, label assignments and the people on them. Labels and people themselves SHALL remain. Purging an issue that is not deleted SHALL fail with `issue_not_deleted` and remove nothing.

#### Scenario: Purging a deleted issue
- **WHEN** deleted issue 4 with deleted sub-issue 5, two comments, a link and the label `review` is purged
- **THEN** issues 4 and 5, their comments, link and label assignments no longer exist, and the label `review` still exists

#### Scenario: Purging a live issue
- **WHEN** issue 4 is not deleted and is purged
- **THEN** the purge fails with `issue_not_deleted` and issue 4 is unchanged

### Requirement: Deleted issues
A deleted issue SHALL be left out of every listing, filter and count of issues, including sub-issue counts, project issue counts and the link-ref filter, unless the listing asks for deleted issues only. Getting a deleted issue by id SHALL return it with its deleted time. Getting an issue that is not deleted SHALL leave out its deleted sub-issues. Updating a deleted issue, or adding a comment, link, label or relation to it, SHALL fail with `issue_deleted`. A deleted issue SHALL NOT be accepted as a parent; giving one SHALL fail with `issue_deleted`, naming `parent_id`.

#### Scenario: Hidden from the list
- **WHEN** open issue 4 is deleted and issues are listed with no filters
- **THEN** issue 4 is not returned

#### Scenario: Listing deleted issues
- **WHEN** issues 4 and 7 are deleted and issues are listed asking for deleted issues only
- **THEN** issues 4 and 7 are returned with their deleted times, and no issue that is not deleted is

#### Scenario: Sub-issue counts
- **WHEN** issue 4 has three sub-issues and one of them is deleted
- **THEN** issue 4 is listed with 2 sub-issues

#### Scenario: Getting a deleted issue
- **WHEN** deleted issue 4 is read by id
- **THEN** it is returned with its deleted time

#### Scenario: Updating a deleted issue
- **WHEN** deleted issue 4 is set to `done`
- **THEN** the update fails with `issue_deleted` and issue 4 is unchanged

#### Scenario: Deleted parent
- **WHEN** an issue is added with parent 4 and issue 4 is deleted
- **THEN** it fails with `issue_deleted` naming `parent_id`, and nothing is stored

### Requirement: Deleting a comment
Deleting a comment SHALL mark it deleted and leave it out when its issue is read. Restoring it SHALL bring it back unchanged. Purging SHALL permanently remove a deleted comment. Deleting a comment that is already deleted SHALL fail with `comment_deleted`, and restoring or purging one that is not deleted SHALL fail with `comment_not_deleted`. Deleting, restoring and purging a comment SHALL set its issue's updated timestamp. A comment on a deleted issue SHALL NOT be deleted, restored or purged on its own; it follows its issue, and trying SHALL fail with `issue_deleted`.

#### Scenario: Deleted comment hidden
- **WHEN** issue 4 has two comments and one is deleted
- **THEN** reading issue 4 returns one comment

#### Scenario: Restoring a comment
- **WHEN** a deleted comment is restored
- **THEN** reading its issue returns it with its original text and time

#### Scenario: Purging a live comment
- **WHEN** a comment that is not deleted is purged
- **THEN** the purge fails with `comment_not_deleted` and the comment is unchanged

#### Scenario: Deleting a comment twice
- **WHEN** a comment is deleted and then deleted again
- **THEN** the second delete fails with `comment_deleted`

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

### Requirement: Updating from the version read
An update SHALL accept an optional positive integer `if_revision` equal to the issue's revision as read. A supplied value outside the supported positive integer range SHALL be rejected as `invalid` naming `if_revision`. After the existing existence and deletion checks, comparison and the complete mutation SHALL happen atomically. A mismatch, including a revision greater than the current one, SHALL be rejected as `issue_stale` naming `if_revision`, before changing data, revision or history, even for an otherwise empty or no-op patch. An update without the precondition SHALL retain its existing behavior. Timestamps SHALL NOT determine whether a write is stale.

#### Scenario: Changed since it was read
- **WHEN** an issue is read, a comment is added to it, and an update supplies the first revision, all with the clock fixed
- **THEN** the update fails as `issue_stale` naming `if_revision`, preserving the intervening change and recording no changeset

#### Scenario: Unchanged since it was read
- **WHEN** an issue is updated with its current revision
- **THEN** the edit applies and an effective change returns a greater revision

#### Scenario: Competing issue updates
- **WHEN** two effective updates to the same issue supply the same current revision
- **THEN** at most one succeeds; after it commits the other fails as `issue_stale` without side effects

#### Scenario: Invalid issue precondition
- **WHEN** an issue update supplies zero or a negative expected revision
- **THEN** it fails as `invalid` naming `if_revision`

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

### Requirement: Today
An open, doing or waiting issue MAY be picked for today, and a doing issue SHALL be, as Doing describes. Picking SHALL record the local calendar date of the machine as the day it was picked, and picking an issue already picked SHALL keep the day it was first picked. A pick SHALL stay, from one day to the next, until the issue is unpicked, snoozed, closed or moved to someday; a doing issue SHALL NOT be unpicked or snoozed. Picking and snoozing SHALL each clear the other, and a write that does both SHALL be rejected as `invalid` naming `today` before anything changes. Picking a closed issue SHALL be rejected as `invalid` naming `today`. An issue SHALL be in Today when it is picked, and in no other way: a due date or a snooze SHALL NOT put it there.

Picking an issue whose resulting status is `someday` SHALL be rejected as `invalid` naming `today`; promoting it to `open` and picking it in the same write SHALL be allowed.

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

### Requirement: Persisted issue revisions
Every issue SHALL have a persisted integer `revision` in the range 1 through 9007199254740991, initialized to 1 for newly created records and existing records migrated from an older database, including deleted records. Effective changes SHALL advance it within the same transaction as data and history. A write that would exhaust this range SHALL fail atomically as an internal error instead of wrapping or losing precision. Revisions SHALL never go backwards or be reused for a surviving record, including after delete and restore. Rollbacks, rejected writes and no-ops SHALL leave it unchanged. Revision metadata SHALL NOT create a separate history entry or a business-field diff. Full issue reads and write results SHALL expose the revision. Timestamps SHALL keep their existing precision and meaning. A revision identifies the record and its owned data, not a consistent snapshot of all referenced entities or derived values.

#### Scenario: Existing issue gets a revision
- **WHEN** a database containing live and deleted issue records is upgraded
- **THEN** each record has revision 1 and all previous data and history are preserved

#### Scenario: Issue no-op and rollback
- **WHEN** a current-revision patch makes no effective change, or a mutation fails and rolls back
- **THEN** the issue's revision and history remain unchanged

#### Scenario: Issue restored after a read
- **WHEN** an issue is read, deleted and restored, then updated using the revision first read
- **THEN** the update fails as `issue_stale` even if all operations shared the same timestamp

### Requirement: Changes covered by issue revisions
An issue revision SHALL advance for effective issue-field edits, person-role membership changes, comment addition, edit, deletion, restoration or purge, label attachment or removal, link addition or removal, relation addition or removal at both endpoints, and deletion or restoration of the issue. An update that changes fields and adds a comment in one write MAY advance the revision once or more. Cascaded deletion and restoration SHALL advance each affected issue. Purging a person or project SHALL advance surviving issues whose stored membership or project changes; purging an issue SHALL advance surviving relation endpoints whose relations are removed. Creating an issue with initial owned data SHALL start at revision 1. A compound write MAY advance a revision more than once; callers SHALL only compare for equality. A referenced person's name, project presentation, another issue's status or derived child counts SHALL NOT on their own require a revision change on this issue.

#### Scenario: Owned data changed within one second
- **WHEN** an effective comment, label, link, role or relation mutation occurs with the clock fixed
- **THEN** each affected issue has a greater revision, and a patch using its previous revision fails as `issue_stale`

#### Scenario: Comment edit covered
- **WHEN** issue 4 is read, one of its comments is edited, and an update then supplies the revision first read
- **THEN** the update fails as `issue_stale`

#### Scenario: Cascades invalidate affected records
- **WHEN** a subtree is deleted or restored, a person or project purge changes surviving issues, or an issue purge removes relations from surviving endpoints
- **THEN** each surviving issue whose own stored data changed has a greater revision

#### Scenario: Compound duplicate write
- **WHEN** an open issue is marked a duplicate and automatically dropped in the same write
- **THEN** both relation endpoints have greater revisions and the source is dropped atomically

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

### Requirement: Someday
Adding or updating an issue SHALL accept status `someday`. Entering someday SHALL clear any existing Today pick, snooze and waiting-on set, clear any closed time, and preserve other fields unless explicitly changed, including due date, priority, owed-to people, project, links and relations. Supplying a nonempty waiting-on set for a resulting someday issue SHALL fail under the existing waiting rules. Supplying `today: true` or a nonempty snooze for that resulting status SHALL fail atomically as `invalid` naming the conflicting field. A false Today value or cleared snooze SHALL be allowed. A no-op SHALL not advance revision or write history; effective changes SHALL follow the existing revision and history rules.

Promoting someday to open SHALL leave it unpicked and unsnoozed. Explicit transitions from someday to doing or waiting SHALL apply those statuses' rules; doing selects Today and waiting requires people. Closing someday SHALL use the existing done/dropped rules. Moving doing to someday SHALL end its time-doing stretch. A status change SHALL NOT move parents, sub-issues, or dependent issues. No bulk movement or confirmation model SHALL be introduced.

#### Scenario: Set work aside
- **WHEN** a picked waiting issue with owed-to people and a due date is changed to someday
- **THEN** it is someday, unpicked and not waiting on anyone, retains its owed-to people and due date, and records one effective status transition with its associated field changes

#### Scenario: Set snoozed work aside
- **WHEN** a snoozed open issue is changed to someday without explicitly setting a snooze
- **THEN** its old snooze is cleared

#### Scenario: Conflicting someday input
- **WHEN** an add or update sets the resulting status to someday together with a Today pick, a nonempty snooze or nonempty waiting-on people
- **THEN** the operation is rejected with `invalid` naming the conflicting field and no data or history changes

#### Scenario: Promote a possibility
- **WHEN** a someday issue is changed to open
- **THEN** it becomes eligible for Backlog, without being picked for Today

#### Scenario: Start a possibility
- **WHEN** a someday issue is changed to doing
- **THEN** it is picked for Today and begins a doing stretch

#### Scenario: End a doing stretch by setting aside
- **WHEN** a doing issue is changed to someday
- **THEN** its current doing stretch ends and its Today pick is cleared

#### Scenario: No cascading status change
- **WHEN** an issue with a parent, sub-issues and dependents is moved to someday
- **THEN** those other issues keep their statuses and picks

#### Scenario: Reconsider closed work
- **WHEN** a done or dropped issue is changed to someday
- **THEN** its closed time is cleared and it remains unpicked

### Requirement: Editing a comment
Editing a comment SHALL replace its body, checked as a new comment's body is, and SHALL keep the time it was added, its entry point and its attachment. Editing SHALL set the comment's edited time and its issue's updated timestamp. An edit that gives the body the comment already has SHALL write nothing. Editing a deleted comment SHALL fail with `comment_deleted`, a comment that does not exist with `comment_not_found`, and a comment on a deleted issue with `issue_deleted`.

#### Scenario: Editing a comment
- **WHEN** comment 12 on issue 4, added on 2026-12-01, is edited to `Dana runs QA on Friday` on 2026-12-03
- **THEN** reading issue 4 returns comment 12 with that body, added on 2026-12-01 and edited on 2026-12-03, with its entry point and attachment unchanged

#### Scenario: Unchanged edit
- **WHEN** a comment is edited to the body it already has
- **THEN** nothing is written and its issue's revision is unchanged

#### Scenario: Editing a deleted comment
- **WHEN** a deleted comment is edited
- **THEN** it fails with `comment_deleted` and the comment is unchanged

#### Scenario: Empty edit
- **WHEN** a comment is edited to an empty body
- **THEN** it is rejected and the comment is unchanged

### Requirement: Comment counts
Every issue read, alone or in a list, SHALL carry its number of comments that are not deleted.

#### Scenario: Count leaves out deleted comments
- **WHEN** issue 4 has three comments and one is deleted
- **THEN** issue 4 is read and listed with a comment count of 2

### Requirement: Preferences
The store SHALL keep preferences, each a key and a text value, in a table added by a schema upgrade that keeps every existing record. Reading a key that has no value SHALL answer that it has none, not an error. Writing a key SHALL replace its value, and writing an empty value SHALL remove the key. A key SHALL be at most 200 characters and a value at most 4000; a longer one SHALL be rejected as `invalid` naming `key` or `value`, changing nothing. Preferences SHALL record no history, advance no revision and change no issue, project, person or label, and SHALL NOT be offered through the HTTP API, MCP or the command line.

#### Scenario: Written and read
- **WHEN** `view:/backlog` is written as `priority=high` and then read
- **THEN** the read answers `priority=high`, and the history has no new entry

#### Scenario: Removed by an empty value
- **WHEN** `view:/backlog` has a value and is written as empty
- **THEN** a read answers that it has none

#### Scenario: Too long
- **WHEN** a value of 4001 characters is written
- **THEN** it is rejected as `invalid` naming `value`, and the key keeps its previous value

#### Scenario: Upgrade keeps the data
- **WHEN** a database from before this change is opened
- **THEN** it is upgraded with an empty preferences table and every issue, comment and history entry is as before
