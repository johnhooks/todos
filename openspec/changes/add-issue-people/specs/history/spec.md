## MODIFIED Requirements

### Requirement: Change kinds
Changes SHALL be recorded as follows. Who an issue waits on and who it is owed to SHALL be recorded as lists of person ids in ascending order, an empty set as empty.

| Write | Change | Concerns | Fields |
|---|---|---|---|
| Issue added | `issue_created` | the issue | every field set, as new values |
| Issue updated | `issue_updated` | the issue | the changed fields |
| Issue deleted or restored | `issue_deleted`, `issue_restored` | each issue whose deleted mark changed | none |
| Label put on or taken off | `label_added`, `label_removed` | the issue | the label name |
| Link added or removed | `link_added`, `link_removed` | the issue | the link's ref and URL |
| Comment added, deleted or restored | `comment_added`, `comment_deleted`, `comment_restored` | the comment and its issue | none |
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
- **THEN** one changeset with operation `update_person` holds a `person_updated` change for person 3 recording `github` from empty to `samlee`

#### Scenario: Waiting on two people
- **WHEN** open issue 4 is set to `waiting` on persons 5 and 3
- **THEN** one changeset holds an `issue_updated` change for issue 4 recording status from `open` to `waiting` and `waiting_on` from empty to `[3, 5]`

#### Scenario: Purging a person on an issue
- **WHEN** deleted person 3 is purged and waiting issue 4 waits on person 3 alone
- **THEN** a changeset with operation `purge_person` holds an `issue_updated` change for issue 4 recording `waiting_on` from `[3]` to empty and status from `waiting` to `open`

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
