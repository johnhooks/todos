## MODIFIED Requirements

### Requirement: Blocked issues
An issue SHALL be blocked while at least one live issue that blocks it is `open`, `doing`, `waiting` or `someday`. Blocked SHALL NOT be a status; closing, deleting or removing the blocker SHALL unblock it with no change to the blocked issue. Every listed issue SHALL carry the ids of the issues currently blocking it. Listing SHALL accept a `blocked` field taking `is` true, for blocked issues only, or false, for the rest.

#### Scenario: Blocker closed
- **WHEN** issue 4 blocks issue 7 and issue 4 is set to `done`
- **THEN** issue 7 is no longer blocked and is not returned by a blocked-only list

#### Scenario: Blocked list
- **WHEN** issue 4 blocks 7 and issues are listed with `blocked` `is` true
- **THEN** issue 7 is returned with blocker 4, and issue 4 is not

#### Scenario: Doing blocker
- **WHEN** issue 4 blocks issue 7 and issue 4 is set to `doing`
- **THEN** issue 7 is still blocked by 4

#### Scenario: Someday blocker
- **WHEN** issue 4 blocks issue 7 and issue 4 is moved to someday
- **THEN** issue 7 stays blocked by 4 with its status unchanged; explicit blocked queries still report the dependency

### Requirement: Duplicates
Marking an issue a duplicate of another SHALL, in the same write, set it to `dropped` if it is `open`, `doing`, `waiting` or `someday`. An issue SHALL be a duplicate of at most one issue. Duplicates SHALL NOT chain: an issue that is already a duplicate SHALL NOT be the original of another duplicate, the rejection naming the issue it duplicates, and an issue that has duplicates SHALL NOT itself be marked a duplicate. Removing a duplicate relation SHALL NOT change either issue's status.

#### Scenario: Marking a duplicate
- **WHEN** open issue 4 is marked a duplicate of issue 7
- **THEN** issue 4 is `dropped` with a closed time, and is a duplicate of 7

#### Scenario: Duplicate of a duplicate
- **WHEN** issue 4 is a duplicate of 7, and issue 9 is then marked a duplicate of 4
- **THEN** it is rejected with a message naming issue 7

#### Scenario: Second original
- **WHEN** issue 4 is a duplicate of 7, and issue 4 is then marked a duplicate of 9
- **THEN** it is rejected

#### Scenario: Marking a doing issue a duplicate
- **WHEN** doing issue 4 is marked a duplicate of issue 7
- **THEN** issue 4 is `dropped` and no longer picked for today

#### Scenario: Marking a someday duplicate
- **WHEN** a someday issue is marked a duplicate of another issue
- **THEN** the someday issue becomes dropped with a closed time in the same write
