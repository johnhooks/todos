## ADDED Requirements

### Requirement: Updating a person from the version read
An update SHALL accept the updated timestamp of the person as the caller read it. When given, and the person's updated timestamp differs from it, compared as instants to the second, the update SHALL be rejected as `person_stale` naming `if_updated_at`, before anything changes, and SHALL record no history. An update without it SHALL behave as before.

#### Scenario: Person changed since it was read
- **WHEN** a person is read, their notes are then edited, and they are updated with the updated timestamp first read
- **THEN** the update is rejected as `person_stale` naming `if_updated_at`, their fields keep the edit, and no changeset is recorded for the update

#### Scenario: Person unchanged since it was read
- **WHEN** a person is updated with their current updated timestamp written in another offset
- **THEN** the update applies
