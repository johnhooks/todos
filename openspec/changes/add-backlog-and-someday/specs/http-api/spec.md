
## ADDED Requirements

### Requirement: Someday status over HTTP
Existing issue creation and patch endpoints SHALL accept `someday` through the status field, and issue responses SHALL preserve that value. List views SHALL accept explicit someday filters and retain the store's default exclusion. Store validation, error mapping, revisions and stale-write preconditions SHALL apply unchanged. No new endpoint SHALL be required.

#### Scenario: Someday through the HTTP client
- **WHEN** a client creates a someday issue, reads it, and promotes it with its expected revision
- **THEN** the returned models preserve the status and revision at each step, with the same behavior as the store service
