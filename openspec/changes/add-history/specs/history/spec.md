## Purpose

History records every change to the list as it happens, with what changed from what, so an issue or project can be walked back through time and the day's activity can be summarised.

## ADDED Requirements

### Requirement: Recording changes
Every write that changes an issue, project, comment, label assignment or link SHALL record history events in the same transaction as the change, so both are stored or neither is. A write that is rejected, or that changes nothing, SHALL record no event. Each event SHALL hold the time of the change, its kind, the issue, project or comment it concerns, the entry point and reason if given, and for each changed field its old and new value. The updated timestamp SHALL NOT be recorded as a changed field, since every event carries its own time.

#### Scenario: Closing an issue
- **WHEN** open issue 4 is set to `done`
- **THEN** one event for issue 4 is recorded with status from `open` to `done` and closed time from empty to the time of the change

#### Scenario: Unchanged update
- **WHEN** issue 4 is updated with its current title
- **THEN** no event is recorded

#### Scenario: Rejected update
- **WHEN** issue 4 is set to status `blocked`
- **THEN** the update is rejected and no event is recorded

### Requirement: Event kinds
Events SHALL be recorded as follows:

| Change | Event | Concerns | Fields |
|---|---|---|---|
| Issue added | `issue_created` | the issue | every field set, as new values |
| Issue updated | `issue_updated` | the issue | the changed fields |
| Issue deleted or restored | `issue_deleted`, `issue_restored` | each issue whose deleted mark changed | none |
| Label put on or taken off | `label_added`, `label_removed` | the issue | the label name |
| Link added or removed | `link_added`, `link_removed` | the issue | the link's ref and URL |
| Comment added, deleted or restored | `comment_added`, `comment_deleted`, `comment_restored` | the comment and its issue | none |
| Project created or updated | `project_created`, `project_updated` | the project | as for issues |
| Project deleted or restored | `project_deleted`, `project_restored` | the project | none |
| Project purged | `issue_updated` | each issue that was in it | the project, from the purged project to none |

#### Scenario: Deleting a sub-tree
- **WHEN** issue 4 with sub-issue 5 is deleted
- **THEN** an `issue_deleted` event is recorded for issue 4 and one for issue 5, with the same time

#### Scenario: Purging a project
- **WHEN** deleted project 2 holding issue 4 is purged
- **THEN** an `issue_updated` event for issue 4 records its project changing from 2 to none

#### Scenario: Adding a link
- **WHEN** `https://github.com/acme/repo/pull/12` is linked to issue 4
- **THEN** a `link_added` event for issue 4 records ref `acme/repo#12` and that URL

### Requirement: Entry point and reason
A write SHALL accept an optional entry point naming where it came from, such as `cli`, `web` or `mcp` with the directory of the session, and an optional reason. Both SHALL be one line, trimmed, and stored on every event the write records. A write without them SHALL record events with both empty.

#### Scenario: Reason given
- **WHEN** issue 4 is set to `dropped` through the CLI with the reason `superseded by ABC-9`
- **THEN** its event has entry point `cli` and reason `superseded by ABC-9`

#### Scenario: Multi-line reason
- **WHEN** an update is given a reason containing a line break
- **THEN** it is rejected and nothing is changed or recorded

### Requirement: Reading history
History SHALL be readable for one issue, for one project, or for every event at or after a given time, each oldest first. An issue's history SHALL include the events of its comments, labels and links. History SHALL be readable for a deleted issue or project. Reading the history of an issue or project that does not exist SHALL fail with a not-found error.

#### Scenario: One timeline
- **WHEN** issue 4 is added, labelled `review`, commented on and set to `done`
- **THEN** its history returns `issue_created`, `label_added`, `comment_added` and `issue_updated`, in that order

#### Scenario: Since a time
- **WHEN** history is read since 09:00 today
- **THEN** every event at or after 09:00 is returned, for any issue or project, oldest first

### Requirement: Purging erases history
Purging an issue SHALL erase the events of every issue it removes, including their comment, label and link events. Purging a comment SHALL erase the events that concern it. Purging a project SHALL erase the project's own events and SHALL keep its issues' events.

#### Scenario: Purged issue
- **WHEN** deleted issue 4 is purged and its history is read
- **THEN** the read fails with a not-found error, and no event concerning issue 4 or its comments remains

#### Scenario: Purged comment
- **WHEN** a deleted comment on issue 4 is purged
- **THEN** issue 4's history no longer has that comment's events, and its other events remain

### Requirement: Existing records
Records stored before history existed SHALL have no events back-filled. Their history SHALL begin with their first change after it.

#### Scenario: Issue from before
- **WHEN** an issue added before the upgrade is set to `done` after it
- **THEN** its history holds that one `issue_updated` event
