## MODIFIED Requirements

### Requirement: Ids are never reused
An issue, project, comment, link, label, changeset or change SHALL never be given the id of one that existed before, even after that one is removed or purged, so a saved id always names the same record. For links and labels upgraded from the earlier reusable-ID schema, this guarantee SHALL cover records present at upgrade and IDs assigned afterward; IDs removed before upgrade cannot be recovered. The upgrade SHALL preserve existing IDs, data and relationships.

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
- **THEN** every existing row and assignment is preserved, and newly generated link and label IDs continue above their respective existing maximum IDs
