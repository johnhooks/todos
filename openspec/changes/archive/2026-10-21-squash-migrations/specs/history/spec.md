## REMOVED Requirements

### Requirement: Ids are never reused
**Reason**: Its clause and scenario on links and labels upgraded from reusable ids cover an upgrade that no longer exists; the rule itself continues as Ids are not reused.
**Migration**: None; see Ids are not reused.

### Requirement: Existing records
**Reason**: No database holds records from before history; the one schema has history from the start.
**Migration**: None.

## ADDED Requirements

### Requirement: Ids are not reused
An issue, project, person, comment, link, label, relation, changeset or change SHALL never be given the id of one that existed before, even after that one is removed or purged, so a saved id always names the same record.

#### Scenario: Newest project purged
- **WHEN** project 2 is the newest project, it is deleted and purged, and a project is created
- **THEN** the new project's id is greater than 2

#### Scenario: Newest link removed
- **WHEN** the newest link is removed and another link is added
- **THEN** the new link has an id greater than the removed link

#### Scenario: Newest label removed
- **WHEN** the newest label row is removed and another label is created
- **THEN** the new label has an id greater than the removed label
