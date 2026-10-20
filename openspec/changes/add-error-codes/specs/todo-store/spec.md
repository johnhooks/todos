## MODIFIED Requirements

### Requirement: Schema upgrades
Opening the store SHALL bring an older database up to the current schema without losing data. Opening a database written by a newer version SHALL fail with `upgrade_needed` and a message that says so, and SHALL leave the file unchanged. An upgrade that cannot be applied to the data, such as two project or label names that become duplicates under the current rules, SHALL fail and leave the file unchanged.

#### Scenario: Older database
- **WHEN** a database created by an earlier version is opened
- **THEN** its schema is upgraded and its existing issues are unchanged

#### Scenario: Newer database
- **WHEN** a database whose schema version is higher than the store knows is opened
- **THEN** opening fails with `upgrade_needed` and a message naming both versions, and the file is not modified

#### Scenario: Names that clash under the new rules
- **WHEN** a database holding projects `Équipe` and `équipe` is upgraded to a version that folds case in any script
- **THEN** opening fails and the file is not modified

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
Purging SHALL permanently remove a deleted issue and every sub-issue below it at any depth, with their comments, links and label assignments. Labels themselves SHALL remain. Purging an issue that is not deleted SHALL fail with `issue_not_deleted` and remove nothing.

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

### Requirement: Updating from the version read
An update SHALL accept the updated timestamp of the issue as the caller read it. When given, and the issue's updated timestamp differs from it, compared as instants to the second, the update SHALL be rejected as `issue_stale` naming `if_updated_at`, before anything changes, and SHALL record no history. Every write that moves an issue's updated timestamp SHALL count as a change, including adding or deleting a comment, a label, a link or a relation. An update without it SHALL behave as before.

#### Scenario: Changed since it was read
- **WHEN** an issue is read, a comment is then added to it, and it is updated with the updated timestamp first read
- **THEN** the update is rejected as `issue_stale` naming `if_updated_at`, its fields are unchanged, and no changeset is recorded for the update

#### Scenario: Unchanged since it was read
- **WHEN** an issue is updated with its current updated timestamp written in another offset
- **THEN** the update applies
