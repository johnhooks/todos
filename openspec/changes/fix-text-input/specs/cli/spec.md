## ADDED Requirements

### Requirement: Text output
Text output SHALL print a control character other than a line break, or a bidirectional embedding, override or isolate character, from a stored value as a visible escape such as `\x1b` or `‮`, so a stored value cannot move the cursor, change the terminal or reorder the line. A tab in a single-line value SHALL be printed as an escape too, so it cannot start a new column. JSON output SHALL print values unchanged.

#### Scenario: Escape stored before the rules
- **WHEN** an issue stored before the text rules has a title holding an ESC character and `todos list` is run
- **THEN** the row prints the title with `\x1b` in place of the ESC character, and the rest of the row is intact

#### Scenario: JSON unchanged
- **WHEN** the same issue is shown with `todos show 4 --json`
- **THEN** the title in the JSON holds the ESC character, escaped as JSON escapes it
