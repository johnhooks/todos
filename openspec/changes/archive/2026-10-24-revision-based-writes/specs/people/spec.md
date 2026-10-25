## MODIFIED Requirements

### Requirement: Updating a person from the version read
An update SHALL accept an optional positive integer `if_revision` equal to the person's revision as read. A supplied value outside the supported positive integer range SHALL be rejected as `invalid` naming `if_revision`. After the existing existence and deletion checks, comparison and the complete mutation SHALL happen atomically. A mismatch, including a revision greater than the current one, SHALL be rejected as `person_stale` naming `if_revision`, before changing data, revision or history, even for an otherwise empty or no-op patch. An update without the precondition SHALL retain its existing behavior. Timestamps SHALL NOT determine whether a write is stale.

#### Scenario: Person changed since it was read
- **WHEN** a person is read, their notes are edited, and an update supplies the first revision, all with the clock fixed
- **THEN** the update fails as `person_stale` naming `if_revision`, preserving the intervening change and recording no changeset

#### Scenario: Person unchanged since it was read
- **WHEN** a person is updated with its current revision
- **THEN** the edit applies and an effective change returns a greater revision

#### Scenario: Competing person updates
- **WHEN** two effective updates to the same person supply the same current revision
- **THEN** at most one succeeds; after it commits the other fails as `person_stale` without side effects

#### Scenario: Invalid person precondition
- **WHEN** a person update supplies zero or a negative expected revision
- **THEN** it fails as `invalid` naming `if_revision`

## ADDED Requirements

### Requirement: Persisted person revisions
Every person SHALL have a persisted integer `revision` in the range 1 through 9007199254740991, initialized to 1 for newly created records and existing records migrated from an older database, including deleted records. Effective changes SHALL advance it within the same transaction as data and history. A write that would exhaust this range SHALL fail atomically as an internal error instead of wrapping or losing precision. Revisions SHALL never go backwards or be reused for a surviving record, including after delete and restore. Rollbacks, rejected writes and no-ops SHALL leave it unchanged. Revision metadata SHALL NOT create a separate history entry or a business-field diff. Full person reads and write results SHALL expose the revision. Timestamps SHALL keep their existing precision and meaning. A revision identifies the record and its owned data, not a consistent snapshot of all referenced entities or derived values.

#### Scenario: Existing person gets a revision
- **WHEN** a database containing live and deleted person records is upgraded
- **THEN** each record has revision 1 and all previous data and history are preserved

#### Scenario: Person no-op and rollback
- **WHEN** a current-revision patch makes no effective change, or a mutation fails and rolls back
- **THEN** the person's revision and history remain unchanged

#### Scenario: Person restored after a read
- **WHEN** a person is read, deleted and restored, then updated using the revision first read
- **THEN** the update fails as `person_stale` even if all operations shared the same timestamp

### Requirement: Changes covered by person revisions
A person's revision SHALL advance for effective changes to name, notes, private notes or identities, and deletion or restoration. Merely assigning that person to an issue SHALL NOT change the person's revision. Private-note changes SHALL invalidate previous revisions even for clients that cannot read private notes.

#### Scenario: Private notes and identities invalidate a read
- **WHEN** private notes or an identity list changes with the clock fixed
- **THEN** the person's revision advances and an update using the earlier revision fails as `person_stale`
