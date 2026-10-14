## MODIFIED Requirements

### Requirement: Listing labels
The store SHALL list every label with the number of open and waiting issues carrying it, not counting deleted issues, ordered by name.

#### Scenario: Counts
- **WHEN** `review` is on two open issues and one done issue
- **THEN** it is listed with a count of 2

#### Scenario: Deleted issue not counted
- **WHEN** `review` is on two open issues and one of them is deleted
- **THEN** it is listed with a count of 1
