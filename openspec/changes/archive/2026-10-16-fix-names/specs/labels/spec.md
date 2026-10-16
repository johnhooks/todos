## MODIFIED Requirements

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
