## MODIFIED Requirements

### Requirement: Deleting a person
Deleting a person SHALL mark them deleted with the time of the change, and SHALL leave them on the issues they are on; restoring them SHALL clear the mark. Purging SHALL permanently remove a deleted person and take them off every issue, live or deleted: an issue owed to them SHALL no longer be, and an issue waiting on them SHALL no longer wait on them and SHALL become `open` when no one is left for it to wait on. The issues themselves SHALL remain. Deleting or updating a deleted person SHALL fail with `person_deleted`, and restoring or purging one who is not deleted SHALL fail with `person_not_deleted`.

#### Scenario: Purging a person
- **WHEN** deleted person `Sam Lee` is purged
- **THEN** no person has that id, and a person named `Sam Lee` can be created

#### Scenario: Purging a live person
- **WHEN** a person who is not deleted is purged
- **THEN** the purge fails with `person_not_deleted` and the person is unchanged

#### Scenario: Purging a person on issues
- **WHEN** deleted person 3 is purged, waiting issue 4 waits on person 3 alone, waiting issue 5 waits on persons 3 and 6, and issue 7 is owed to person 3
- **THEN** issue 4 is `open` and waits on no one, issue 5 is still `waiting` on person 6 alone, issue 7 is owed to no one, and all three issues still exist
