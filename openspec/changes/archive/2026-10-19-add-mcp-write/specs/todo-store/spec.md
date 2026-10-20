## ADDED Requirements

### Requirement: Updating from the version read
An update SHALL accept the updated timestamp of the issue as the caller read it. When given, and the issue's updated timestamp differs from it, compared as instants to the second, the update SHALL be rejected as a conflict naming `if_updated_at`, before anything changes, and SHALL record no history. Every write that moves an issue's updated timestamp SHALL count as a change, including adding or deleting a comment, a label, a link or a relation. An update without it SHALL behave as before.

#### Scenario: Changed since it was read
- **WHEN** an issue is read, a comment is then added to it, and it is updated with the updated timestamp first read
- **THEN** the update is rejected as a conflict naming `if_updated_at`, its fields are unchanged, and no changeset is recorded for the update

#### Scenario: Unchanged since it was read
- **WHEN** an issue is updated with its current updated timestamp written in another offset
- **THEN** the update applies
