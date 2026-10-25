## MODIFIED Requirements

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

## ADDED Requirements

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
An issue revision SHALL advance for effective issue-field edits, person-role membership changes, comment addition or deletion, label attachment or removal, link addition or removal, relation addition or removal at both endpoints, and deletion or restoration of the issue. Cascaded deletion and restoration SHALL advance each affected issue. Purging a person or project SHALL advance surviving issues whose stored membership or project changes; purging an issue SHALL advance surviving relation endpoints whose relations are removed. Creating an issue with initial owned data SHALL start at revision 1. A compound write MAY advance a revision more than once; callers SHALL only compare for equality. A referenced person's name, project presentation, another issue's status or derived child counts SHALL NOT on their own require a revision change on this issue.

#### Scenario: Owned data changed within one second
- **WHEN** an effective comment, label, link, role or relation mutation occurs with the clock fixed
- **THEN** each affected issue has a greater revision, and a patch using its previous revision fails as `issue_stale`

#### Scenario: Cascades invalidate affected records
- **WHEN** a subtree is deleted or restored, a person or project purge changes surviving issues, or an issue purge removes relations from surviving endpoints
- **THEN** each surviving issue whose own stored data changed has a greater revision

#### Scenario: Compound duplicate write
- **WHEN** an open issue is marked a duplicate and automatically dropped in the same write
- **THEN** both relation endpoints have greater revisions and the source is dropped atomically
