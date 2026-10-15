## MODIFIED Requirements

### Requirement: Change kinds
Changes SHALL be recorded as follows:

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

### Requirement: Purging erases history
Purging an issue SHALL erase the changes of every issue it removes, including their comment, label, link and relation changes, and every change on another issue that names a removed issue as the other end of a relation. Purging a comment SHALL erase the changes that concern it. Purging a project SHALL erase the project's own changes and SHALL keep its issues' changes. A changeset left with no changes, including the purge's own, SHALL be removed.

#### Scenario: Purged issue
- **WHEN** deleted issue 4 is purged and its history is read
- **THEN** the read fails with a not-found error, no change concerning issue 4 or its comments remains, and no changeset is left empty

#### Scenario: Purged comment
- **WHEN** a deleted comment on issue 4 is purged
- **THEN** issue 4's history no longer has that comment's changes, and its other changes remain

#### Scenario: Purged end of a relation
- **WHEN** issue 4 blocked issue 7, and issue 4 is deleted and purged
- **THEN** issue 7's history has no change naming issue 4, and its other changes remain

### Requirement: Ids are never reused
An issue, project, comment, link, label, relation, changeset or change SHALL never be given the id of one that existed before, even after that one is removed or purged, so a saved id always names the same record. For links and labels upgraded from the earlier reusable-id schema, this guarantee SHALL cover records present at upgrade and ids assigned afterward; ids removed before upgrade cannot be recovered. The upgrade SHALL preserve existing ids, data and relationships.

#### Scenario: Newest project purged
- **WHEN** project 2 is the newest project, it is deleted and purged, and a project is created
- **THEN** the new project's id is greater than 2

#### Scenario: Newest link removed
- **WHEN** the newest link is removed and another link is added
- **THEN** the new link has an id greater than the removed link

#### Scenario: Newest label removed
- **WHEN** the newest label row is removed and another label is created
- **THEN** the new label has an id greater than the removed label

#### Scenario: Existing links and labels upgraded
- **WHEN** a database with links, cached link state, labels and label assignments is upgraded
- **THEN** every existing row and assignment is preserved, and newly generated link and label ids continue above their respective existing maximum ids
