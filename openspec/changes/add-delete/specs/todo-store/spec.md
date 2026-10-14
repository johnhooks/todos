## MODIFIED Requirements

### Requirement: Statuses
An issue's status SHALL be one of `open`, `waiting`, `done` or `dropped`. Any other value SHALL be rejected. An issue that no longer matters SHALL be `dropped`; deleting is for issues that should not have existed, and is covered by Deleting an issue.

#### Scenario: Unknown status
- **WHEN** an issue is added or updated with status `blocked`
- **THEN** the change is rejected and the issue is unchanged

### Requirement: Comments
A comment SHALL be non-empty markdown text added to an existing issue, stored with the time it was added. Comments SHALL never be edited, and SHALL NOT change the issue's notes. Adding a comment SHALL set the issue's updated timestamp. A comment SHALL be removable only as described in Deleting a comment.

#### Scenario: Adding a comment
- **WHEN** the comment `PM wants the existing checkout flow` is added to issue 4
- **THEN** issue 4 has that comment with its time, and its notes are unchanged

#### Scenario: Empty comment
- **WHEN** an empty comment is added
- **THEN** it is rejected

## ADDED Requirements

### Requirement: Deleting an issue
Deleting an issue SHALL mark it deleted with the time of the change and SHALL keep all of its data. Deleting SHALL also mark deleted, with the same time, every sub-issue below it at any depth that is not already deleted. Deleting an issue that is already deleted SHALL fail with a conflict error. Deleting an issue that does not exist SHALL fail with a not-found error.

#### Scenario: Deleting a sub-tree
- **WHEN** issue 4 has sub-issue 5, which has sub-issue 6, and issue 4 is deleted
- **THEN** issues 4, 5 and 6 are deleted with the same time, and their titles, comments, links and labels are still stored

#### Scenario: Deleting twice
- **WHEN** issue 4 is deleted and then deleted again
- **THEN** the second delete fails with a conflict error and the deleted time is unchanged

### Requirement: Restoring an issue
Restoring a deleted issue SHALL clear its deleted mark and SHALL clear it on every sub-issue that was deleted at the same time as it. Sub-issues deleted at another time SHALL stay deleted. Restoring an issue whose parent is deleted SHALL fail with a conflict error. Restoring an issue that is not deleted SHALL fail with a conflict error.

#### Scenario: Restoring a sub-tree
- **WHEN** issue 4 with sub-issues 5 and 6 is deleted and then restored
- **THEN** issues 4, 5 and 6 are no longer deleted and every other field is as it was before the delete

#### Scenario: Sub-issue deleted earlier
- **WHEN** sub-issue 5 is deleted, then its parent issue 4 is deleted, then issue 4 is restored
- **THEN** issue 4 is restored and issue 5 stays deleted

#### Scenario: Parent still deleted
- **WHEN** issue 4 and its sub-issue 5 are deleted and issue 5 is restored
- **THEN** the restore fails with a conflict error and issue 5 stays deleted

### Requirement: Purging an issue
Purging SHALL permanently remove a deleted issue and every sub-issue below it at any depth, with their comments, links and label assignments. Labels themselves SHALL remain. Purging an issue that is not deleted SHALL fail with a conflict error and remove nothing.

#### Scenario: Purging a deleted issue
- **WHEN** deleted issue 4 with deleted sub-issue 5, two comments, a link and the label `review` is purged
- **THEN** issues 4 and 5, their comments, link and label assignments no longer exist, and the label `review` still exists

#### Scenario: Purging a live issue
- **WHEN** issue 4 is not deleted and is purged
- **THEN** the purge fails with a conflict error and issue 4 is unchanged

### Requirement: Deleted issues
A deleted issue SHALL be left out of every listing, filter and count of issues, including sub-issue counts, project issue counts and the link-ref filter, unless the listing asks for deleted issues only. Getting a deleted issue by id SHALL return it with its deleted time. Getting an issue that is not deleted SHALL leave out its deleted sub-issues. Updating a deleted issue, or adding a comment, link or label to it, SHALL fail with a conflict error. A deleted issue SHALL NOT be accepted as a parent.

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
- **THEN** the update fails with a conflict error and issue 4 is unchanged

#### Scenario: Deleted parent
- **WHEN** an issue is added with parent 4 and issue 4 is deleted
- **THEN** it is rejected and nothing is stored

### Requirement: Deleting a comment
Deleting a comment SHALL mark it deleted and leave it out when its issue is read. Restoring it SHALL bring it back unchanged. Purging SHALL permanently remove a deleted comment and SHALL fail with a conflict error on one that is not deleted. Deleting, restoring and purging a comment SHALL set its issue's updated timestamp. A comment on a deleted issue SHALL NOT be deleted, restored or purged on its own; it follows its issue.

#### Scenario: Deleted comment hidden
- **WHEN** issue 4 has two comments and one is deleted
- **THEN** reading issue 4 returns one comment

#### Scenario: Restoring a comment
- **WHEN** a deleted comment is restored
- **THEN** reading its issue returns it with its original text and time

#### Scenario: Purging a live comment
- **WHEN** a comment that is not deleted is purged
- **THEN** the purge fails with a conflict error and the comment is unchanged
