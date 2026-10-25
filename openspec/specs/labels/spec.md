# labels Specification

## Purpose

Labels are short names attached to issues, many per issue, used to slice the list across projects and statuses, as labels do in Linear.

## Requirements

### Requirement: Label names
A label name SHALL be a single non-empty line, trimmed, and unique ignoring case, for letters of any script. The first spelling used SHALL be kept as its display name.

#### Scenario: Same label, different case
- **WHEN** the label `Review` exists and `review` is added to an issue
- **THEN** the issue gets the existing `Review` label and no new label is created

#### Scenario: Same label, accented
- **WHEN** the label `Über` exists and `über` is added to an issue
- **THEN** the issue gets the existing `Über` label and no new label is created

#### Scenario: Empty name
- **WHEN** a label with an empty or whitespace name is added
- **THEN** it is rejected

### Requirement: Labelling issues
Adding a label to an issue SHALL create the label if it does not exist. An issue SHALL carry any number of labels, each at most once. Adding a label the issue already has SHALL change nothing. Removing a label from an issue SHALL keep the label for other issues and later use.

#### Scenario: Created on first use
- **WHEN** the label `follow-up` is added to issue 4 and no such label exists
- **THEN** the label is created and issue 4 carries it

#### Scenario: Added twice
- **WHEN** issue 4 already carries `follow-up` and it is added again
- **THEN** nothing changes and nothing is written

#### Scenario: Removed
- **WHEN** `follow-up` is removed from issue 4
- **THEN** issue 4 no longer carries it and the label still exists

### Requirement: Listing labels
The store SHALL list every label with the number of open, doing and waiting issues carrying it, not counting deleted issues, ordered by name.

#### Scenario: Counts
- **WHEN** `review` is on an open issue, a doing issue and a done issue
- **THEN** it is listed with a count of 2

#### Scenario: Deleted issue not counted
- **WHEN** `review` is on two open issues and one of them is deleted
- **THEN** it is listed with a count of 1
