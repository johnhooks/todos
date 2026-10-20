## MODIFIED Requirements

### Requirement: Adding a relation
Both issues SHALL exist and be live: a missing one SHALL fail with `issue_not_found` and a deleted one with `issue_deleted`. An issue SHALL NOT be related to itself. Two issues SHALL have at most one relation between them, whatever its kind or direction; adding a second SHALL be rejected as `relation_exists`, naming the existing one. A `blocks` relation that would make an issue block itself through a chain of preserved blocking relations SHALL be rejected as `relation_cycle`, including paths through deleted issues and issues of any status. Rejection SHALL leave relations, issue update times and history unchanged. Adding a relation SHALL mark both issues updated.

#### Scenario: Second relation between the same issues
- **WHEN** issue 4 blocks issue 7 and issue 7 is then set as related to issue 4
- **THEN** it is rejected as `relation_exists` and the `blocks` relation is unchanged

#### Scenario: Blocking loop
- **WHEN** issue 4 blocks 7 and 7 blocks 9, and 9 is then set to block 4
- **THEN** it is rejected as `relation_cycle`

#### Scenario: Deleted issue
- **WHEN** a relation is added to a deleted issue
- **THEN** it is rejected as `issue_deleted`

#### Scenario: Blocking loop through a deleted issue
- **WHEN** issue 4 blocks 7 and 7 blocks 9, issue 7 is deleted, and 9 is then set to block 4
- **THEN** the addition is rejected as `relation_cycle` without changing relations, issue update times or history
- **AND** restoring issue 7 restores the original chain without a dependency loop

#### Scenario: Inverse spelling of the same loop
- **WHEN** issue 4 blocks 7 and 7 blocks 9, issue 7 is deleted, and 4 is then set as blocked by 9
- **THEN** the addition is rejected as `relation_cycle`

#### Scenario: Closed issues remain part of the dependency check
- **WHEN** issue 4 blocks 7 and 7 blocks 9, issue 7 is done or dropped, and 9 is then set to block 4
- **THEN** the addition is rejected as `relation_cycle`

#### Scenario: A deleted path does not prevent unrelated additions
- **WHEN** issue 4 blocks 7 and 7 blocks 9, issue 7 is deleted, and 9 is set to block 12 with no blocking path from 12 to 9
- **THEN** the addition succeeds

#### Scenario: Purge removes the preserved path
- **WHEN** issue 4 blocks 7 and 7 blocks 9, issue 7 is deleted and purged, and 9 is then set to block 4 with no other blocking path from 4 to 9
- **THEN** the addition succeeds
