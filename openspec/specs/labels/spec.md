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

### Requirement: Labels in an issue write
Adding an issue SHALL take a list of label names, and updating an issue SHALL take a list of names to add and a list to remove. The labels SHALL be changed in the same write as the issue, so the issue change, the label changes and a comment given with it are stored together or not at all, and history SHALL hold them in one changeset. The write SHALL advance the issue's revision once. Each added name SHALL create its label on first use and keep the first spelling used, as Labelling issues says, and the lists SHALL treat names equal ignoring case as one. Adding a label the issue has, or removing one it does not carry, SHALL change nothing; a write that changes nothing else and only does that SHALL store nothing and leave the revision as it was. Names SHALL be checked as Label names says before anything changes, and an update's revision check SHALL come before any of it. Anything refused SHALL leave the issue, its labels and the set of labels as they were.

A name refused as malformed SHALL be refused as invalid, with the field of the list that held it and a message that names the label. A label to remove that does not exist SHALL be refused as `label_not_found`, with the field `remove_labels` and a message that names it. A name that is in both the add list and the remove list SHALL be refused as invalid, naming the label and `remove_labels`. A deleted issue SHALL be refused as it is for any other write.

#### Scenario: Labels with the fields
- **WHEN** open issue 4, carrying `review`, is updated to waiting with `add_labels` `["follow-up"]` and `remove_labels` `["review"]`
- **THEN** issue 4 is waiting and carries `follow-up` only, its revision is one greater, and history holds one changeset with `issue_updated`, `label_added` for `follow-up` and `label_removed` for `review`

#### Scenario: Labels when adding
- **WHEN** an issue is added with the labels `["Review", "review", "billing"]` and no label `review` exists
- **THEN** the issue carries `Review` and `billing`, both labels now exist, and its creation and the two label additions are one changeset

#### Scenario: Bad name stores nothing
- **WHEN** issue 4 is updated with a new title and `add_labels` `["billing", "two\nlines"]`
- **THEN** the update is refused as invalid with the field `add_labels` and a message naming the label, and the title, the labels of issue 4, the set of labels and its revision are unchanged, so `billing` was not created

#### Scenario: Unknown label to remove
- **WHEN** issue 4 is updated with `remove_labels` `["nowhere"]` and no such label exists
- **THEN** it is refused as `label_not_found` with the field `remove_labels` and a message naming `nowhere`, and nothing changes

#### Scenario: Label the issue does not carry
- **WHEN** issue 4 does not carry the existing label `billing` and is updated with `remove_labels` `["billing"]` and nothing else
- **THEN** nothing changes, nothing is written, and the revision is as it was

#### Scenario: Same name in both lists
- **WHEN** issue 4 is updated with `add_labels` `["Billing"]` and `remove_labels` `["billing"]`
- **THEN** it is refused as invalid with the field `remove_labels`, naming the label, and nothing changes

#### Scenario: Stale update with labels
- **WHEN** issue 4 is updated with `add_labels` `["billing"]` and a revision older than the issue's
- **THEN** it is refused as `issue_stale` and `billing` is not created
