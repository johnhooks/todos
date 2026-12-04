## MODIFIED Requirements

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

## ADDED Requirements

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
