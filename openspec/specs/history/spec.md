# history Specification

## Purpose

History records every change to the list as it happens, grouped by the write that made it and with what changed from what, so an issue or project can be walked back through time and the day's activity can be summarised.

## Requirements

### Requirement: Recording changes
Every write that changes an issue, project, person, comment, label assignment or link SHALL record one changeset in the same transaction as the write, so both are stored or neither is. A changeset SHALL hold the time of the write, its operation, the entry point and reason if given, and one change for each record the write touched. A change SHALL hold its kind, the issue, project, person or comment it concerns, and for each changed field its old and new value. A write that is rejected, or that changes nothing, SHALL record nothing. The updated timestamp SHALL NOT be recorded as a changed field, since every changeset carries its own time.

#### Scenario: Closing an issue
- **WHEN** open issue 4 is set to `done`
- **THEN** one changeset with operation `update_issue` is recorded, holding one change for issue 4 with status from `open` to `done` and closed time from empty to the time of the write

#### Scenario: One write, several records
- **WHEN** issue 4 with sub-issue 5 is deleted
- **THEN** one changeset with operation `delete_issue` is recorded, holding an `issue_deleted` change for issue 4 and one for issue 5

#### Scenario: Unchanged update
- **WHEN** issue 4 is updated with its current title
- **THEN** no changeset is recorded

#### Scenario: Rejected update
- **WHEN** issue 4 is set to status `blocked`
- **THEN** the update is rejected and no changeset is recorded

### Requirement: Change kinds
Changes SHALL be recorded as follows. Who an issue waits on and who it is owed to SHALL be recorded as lists of person ids in ascending order, and a person's identities in a service as the list of its values in the order they are returned; an empty list SHALL be recorded as empty. A pick for today SHALL be recorded as the field `today_since`, holding the day it was made, so history shows what was picked each day and what carried over.

| Write | Change | Concerns | Fields |
|---|---|---|---|
| Issue added | `issue_created` | the issue | every field set, as new values |
| Issue updated | `issue_updated` | the issue | the changed fields |
| Issue deleted or restored | `issue_deleted`, `issue_restored` | each issue whose deleted mark changed | none |
| Label put on or taken off | `label_added`, `label_removed` | the issue | the label name |
| Link added or removed | `link_added`, `link_removed` | the issue | the link's ref and URL |
| Comment added, deleted or restored | `comment_added`, `comment_deleted`, `comment_restored` | the comment and its issue | none |
| Comment edited | `comment_updated` | the comment and its issue | `body` |
| Relation added or removed | `relation_added`, `relation_removed` | each of the two issues, naming the other | the relation as seen from that issue: `blocks`, `blocked_by`, `related`, `duplicate_of` or `duplicated_by` |
| Project created or updated | `project_created`, `project_updated` | the project | as for issues |
| Project deleted or restored | `project_deleted`, `project_restored` | the project | none |
| Project purged | `issue_updated` | each issue that was in it | the project, from the purged project to none |
| Person created or updated | `person_created`, `person_updated` | the person | as for issues |
| Person deleted or restored | `person_deleted`, `person_restored` | the person | none |
| Person purged | `issue_updated` | each issue they were on | `waiting_on` and `owed_to` without them, and the status from `waiting` to `open` when no one is left to wait on |

#### Scenario: Purging a project
- **WHEN** deleted project 2 holding issue 4 is purged
- **THEN** a changeset with operation `purge_project` holds an `issue_updated` change for issue 4 recording its project changing from 2 to none

#### Scenario: Adding a link
- **WHEN** `https://github.com/acme/repo/pull/12` is linked to issue 4
- **THEN** a `link_added` change for issue 4 records ref `acme/repo#12` and that URL

#### Scenario: Adding a relation
- **WHEN** issue 4 is set to block issue 7
- **THEN** one changeset holds a `relation_added` change for issue 4 naming 7 with `blocks`, and one for issue 7 naming 4 with `blocked_by`

#### Scenario: Marking a duplicate
- **WHEN** open issue 4 is marked a duplicate of issue 7
- **THEN** one changeset holds `relation_added` changes for both issues and an `issue_updated` change for issue 4 recording its status from `open` to `dropped`

#### Scenario: Setting a person's identity
- **WHEN** person 3 is given the GitHub login `samlee`
- **THEN** one changeset with operation `update_person` holds a `person_updated` change for person 3 recording `github` from empty to `["samlee"]`

#### Scenario: Waiting on two people
- **WHEN** open issue 4 is set to `waiting` on persons 5 and 3
- **THEN** one changeset holds an `issue_updated` change for issue 4 recording status from `open` to `waiting` and `waiting_on` from empty to `[3, 5]`

#### Scenario: Purging a person on an issue
- **WHEN** deleted person 3 is purged and waiting issue 4 waits on person 3 alone
- **THEN** a changeset with operation `purge_person` holds an `issue_updated` change for issue 4 recording `waiting_on` from `[3]` to empty and status from `waiting` to `open`

#### Scenario: Closing a picked issue
- **WHEN** issue 4, picked for today on 2026-10-23, is set to `done` that day
- **THEN** one changeset holds an `issue_updated` change for issue 4 recording status from `open` to `done`, and `today_since` from `2026-10-23` to empty

#### Scenario: Editing a comment
- **WHEN** comment 12 on issue 4 is edited from `QA on Thursday` to `QA on Friday`
- **THEN** one changeset with operation `update_comment` holds a `comment_updated` change for comment 12 and issue 4 recording `body` from `QA on Thursday` to `QA on Friday`

### Requirement: Entry point and reason
A write SHALL accept an optional entry point naming where it came from, such as `cli`, `web` or `mcp` with the directory of the session, and an optional reason. Both SHALL be one line, trimmed, and stored on the write's changeset. A write without them SHALL record a changeset with both empty.

#### Scenario: Reason given
- **WHEN** issue 4 is set to `dropped` through the CLI with the reason `superseded by ABC-9`
- **THEN** its changeset has entry point `cli` and reason `superseded by ABC-9`

#### Scenario: Multi-line reason
- **WHEN** an update is given a reason containing a line break
- **THEN** it is rejected and nothing is changed or recorded

### Requirement: Reading history
History SHALL be read through a view (see `list-query`) with the fields `issue_id` (`is`, an issue id), `project_id` (`is`, a project id), `person_id` (`is`, a person id) and `at` (`before`, `after`, `before_inc`, `after_inc`, `on`, a date or time). A view with `search` SHALL be rejected as invalid. History SHALL be sortable by `at` only, default `asc`, oldest first; changesets at the same second SHALL keep the order they were written in. Paging SHALL count changesets, not changes.

Each changeset returned SHALL carry only the changes that match what was asked for: for an issue, the changes concerning it, including those of its comments, labels and links; for a project, the project's own changes; for a person, the person's own changes. History SHALL be readable for a deleted issue, project or person. Reading the history of an issue, project or person that does not exist SHALL fail with a not-found error.

#### Scenario: One timeline
- **WHEN** issue 4 is added, labelled `review`, commented on and set to `done`
- **THEN** its history returns four changesets whose changes are `issue_created`, `label_added`, `comment_added` and `issue_updated`, in that order

#### Scenario: Only the asked-for record
- **WHEN** issue 4 with sub-issue 5 is deleted and issue 5's history is read
- **THEN** the delete's changeset is returned holding only the change for issue 5

#### Scenario: Since a time
- **WHEN** history is read with `at` `after_inc` 09:00 today
- **THEN** every changeset at or after 09:00 is returned with all its changes, oldest first

#### Scenario: Latest first, one page
- **WHEN** issue 4 has 30 changesets and its history is read sorted by `at` `desc` with `per_page` 10
- **THEN** its 10 most recent changesets are returned, newest first, with total 30 and 3 pages

#### Scenario: Search rejected
- **WHEN** history is read with the search `rebase`
- **THEN** it is rejected as invalid

#### Scenario: A person's history
- **WHEN** person 3 is created and then given a Slack id, and history is read with `person_id` `is` 3
- **THEN** two changesets are returned, holding `person_created` and `person_updated` changes for person 3

### Requirement: Purging erases history
Purging an issue SHALL erase the changes of every issue it removes, including their comment, label, link and relation changes, and every change on another issue that names a removed issue as the other end of a relation. Purging a comment SHALL erase the changes that concern it. Purging a project SHALL erase the project's own changes and SHALL keep its issues' changes. Purging a person SHALL erase the person's own changes and SHALL keep the changes of the issues they were on, as a project purge keeps its issues' changes. A changeset left with no changes, including the purge's own, SHALL be removed.

#### Scenario: Purged issue
- **WHEN** deleted issue 4 is purged and its history is read
- **THEN** the read fails with a not-found error, no change concerning issue 4 or its comments remains, and no changeset is left empty

#### Scenario: Purged comment
- **WHEN** a deleted comment on issue 4 is purged
- **THEN** issue 4's history no longer has that comment's changes, and its other changes remain

#### Scenario: Purged end of a relation
- **WHEN** issue 4 blocked issue 7, and issue 4 is deleted and purged
- **THEN** issue 7's history has no change naming issue 4, and its other changes remain

#### Scenario: Purged person
- **WHEN** deleted person 3 is purged and history is read with `person_id` `is` 3
- **THEN** the read fails with a not-found error and no change concerning person 3 remains

#### Scenario: Purged person's issues
- **WHEN** issue 4 was set to `waiting` on person 3, and person 3 is deleted and purged
- **THEN** issue 4's history still holds the change that set it waiting on person 3

### Requirement: Ids are not reused
An issue, project, person, comment, link, label, relation, changeset or change SHALL never be given the id of one that existed before, even after that one is removed or purged, so a saved id always names the same record.

#### Scenario: Newest project purged
- **WHEN** project 2 is the newest project, it is deleted and purged, and a project is created
- **THEN** the new project's id is greater than 2

#### Scenario: Newest link removed
- **WHEN** the newest link is removed and another link is added
- **THEN** the new link has an id greater than the removed link

#### Scenario: Newest label removed
- **WHEN** the newest label row is removed and another label is created
- **THEN** the new label has an id greater than the removed label
