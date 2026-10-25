## ADDED Requirements

### Requirement: Revisions in JSON records
Issue and person objects in command-line JSON output SHALL include numeric `revision`, including full nested records. Local and remote modes SHALL expose the same value. Lightweight references and ordinary text output SHALL keep their existing shape. Existing editing commands SHALL remain unconditional; this change SHALL NOT add a revision flag or silently read and retry conflicts.

#### Scenario: Revision available to a script
- **WHEN** a command returns an issue or person as JSON in local or remote mode
- **THEN** its full record contains the stored revision as an integer
