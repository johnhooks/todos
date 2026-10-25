## MODIFIED Requirements

### Requirement: Listing labels
The store SHALL list every label with the number of open, doing and waiting issues carrying it, not counting deleted issues, ordered by name.

#### Scenario: Counts
- **WHEN** `review` is on an open issue, a doing issue and a done issue
- **THEN** it is listed with a count of 2

#### Scenario: Deleted issue not counted
- **WHEN** `review` is on two open issues and one of them is deleted
- **THEN** it is listed with a count of 1
