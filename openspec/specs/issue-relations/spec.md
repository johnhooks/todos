# issue-relations Specification

## Purpose

Relations connect issues other than as parent and child: one blocks another, two are related, or one duplicates another. They let the list say what is ready to work on and keep duplicates pointing at their original.

## Requirements

### Requirement: Kinds of relation
A relation SHALL connect two different issues and SHALL be one of `blocks`, `related` or `duplicate`. `blocks` and `duplicate` SHALL have a direction: issue 4 blocks issue 7, which is blocked by issue 4; issue 4 is a duplicate of issue 7, which is duplicated by issue 4. `related` SHALL have none. Any other kind SHALL be rejected.

#### Scenario: Blocks from both sides
- **WHEN** issue 4 is set to block issue 7
- **THEN** issue 4 shows that it blocks 7, and issue 7 shows that it is blocked by 4

#### Scenario: Unknown kind
- **WHEN** a relation of kind `depends` is added
- **THEN** it is rejected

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

### Requirement: Removing a relation
Removing the relation between two issues SHALL delete it whatever its kind, given the issues in either order, and SHALL mark both issues updated. Removing a relation that does not exist SHALL fail with a not-found error.

#### Scenario: Either order
- **WHEN** issue 4 blocks issue 7 and the relation between 7 and 4 is removed
- **THEN** neither issue has a relation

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

### Requirement: Reading relations
An issue's detail SHALL list its relations from its own side as `blocks`, `blocked_by`, `related`, `duplicate_of` or `duplicated_by`, each with the other issue's id, title and status. Relations to deleted issues SHALL be left out while those issues are deleted and SHALL return when they are restored.

#### Scenario: Detail from the blocked side
- **WHEN** issue 4 titled `Rebase the branch` blocks issue 7 and issue 7 is read
- **THEN** its relations include `blocked_by` issue 4, `Rebase the branch`, with its status

#### Scenario: Other issue deleted and restored
- **WHEN** issue 4 is related to issue 7, issue 4 is deleted, and issue 7 is read; then issue 4 is restored and issue 7 is read again
- **THEN** the first read shows no relation and the second shows `related` issue 4

### Requirement: Purging related issues
Purging an issue SHALL remove every relation that has it at either end, without recording a change on the other issue.

#### Scenario: Purged blocker
- **WHEN** deleted issue 4, which blocked issue 7, is purged
- **THEN** issue 7 has no relations and is not blocked

### Requirement: Command line
`todos relate <id> --blocks <id>`, `--blocked-by <id>`, `--related <id>` or `--duplicate-of <id>` SHALL add the relation, given exactly one of those flags exactly once, and print both issues. A kind flag given twice, or given an id that is not a positive whole number, SHALL be a usage error. `todos relate --help` SHALL say for each kind flag which issue the relation runs from and to. `todos unrelate <id> <id>` SHALL remove the relation between them. `todos list --blocked` SHALL list blocked issues only. `todos show` SHALL print a Relations section. A listed issue that is blocked SHALL show `blocked by` and its blockers' ids among its details. In JSON, a listed issue SHALL carry `blocked_by` as an array of ids, and an issue's detail SHALL carry `relations`, each with `kind`, `issue_id`, `title` and `status`.

#### Scenario: Relate from the command line
- **WHEN** `todos relate 7 --blocked-by 4` is run
- **THEN** issue 4 blocks issue 7, both are printed, and it exits 0

#### Scenario: No kind given
- **WHEN** `todos relate 7 4` is run
- **THEN** it prints a usage error naming the four flags and exits 2

#### Scenario: Kind flag twice
- **WHEN** `todos relate 1 --related 2 --related 3` is run
- **THEN** it prints a usage error, relates nothing, and exits 2

#### Scenario: Id zero in a kind flag
- **WHEN** `todos relate 1 --blocks 0` is run
- **THEN** it prints a usage error and exits 2

#### Scenario: Blocked in the list
- **WHEN** issue 4 blocks issue 7 and `todos list` is run
- **THEN** issue 7's details include `blocked by 4`
