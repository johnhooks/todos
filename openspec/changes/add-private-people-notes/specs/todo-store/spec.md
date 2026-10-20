## MODIFIED Requirements

### Requirement: Text values
Every text value the store keeps SHALL be valid UTF-8. Single-line values are an issue's title, who it waits on, who it is owed to and its source; a project's name; a person's name, email, GitHub login, Linear id and Slack id; a label's name; and a write's reason and entry point. They SHALL be trimmed and SHALL NOT hold a control character (tab, DEL and the C1 range included), U+2028, U+2029, or a bidirectional embedding, override or isolate character. Multi-line values are an issue's notes, a project's description, a person's notes and private notes, and a comment's body. They SHALL keep line breaks and tabs, SHALL store `\r\n` as `\n`, and SHALL NOT hold any other control character or a bidirectional character listed above. A required value made only of whitespace and invisible formatting characters, such as a zero-width space or a byte order mark, SHALL count as empty. A value that breaks these rules SHALL be rejected as `invalid`, naming its field. The rules SHALL apply to the values a write sets; a stored value carried over unchanged SHALL NOT be checked again.

#### Scenario: Invalid UTF-8
- **WHEN** an issue is added with a title holding the bytes `FF FE`
- **THEN** it is rejected as `invalid` with field `title`, and nothing is stored

#### Scenario: Escape sequence in a title
- **WHEN** an issue is added with a title holding an ESC character
- **THEN** it is rejected as `invalid` with field `title`

#### Scenario: Tab in a single-line value
- **WHEN** an issue is added owed to `Sam` followed by a tab and `Kim`
- **THEN** it is rejected as `invalid` with field `owed_to`

#### Scenario: Source on one line
- **WHEN** an issue is added with source `acme/repo` followed by a line break and `more`
- **THEN** it is rejected as `invalid` with field `source`

#### Scenario: Right-to-left override
- **WHEN** a project is created with a name holding U+202E
- **THEN** it is rejected as `invalid` with field `name`

#### Scenario: Tabs and line breaks in notes
- **WHEN** an issue is added with notes holding a tab and `\r\n` line breaks
- **THEN** the notes are stored with the tab and with `\n` line breaks

#### Scenario: Escape sequence in a comment
- **WHEN** a comment holding an ESC character is added
- **THEN** it is rejected as `invalid` with field `body`

#### Scenario: Only invisible characters
- **WHEN** an issue is added with a title made only of U+200B
- **THEN** it is rejected as `invalid` with field `title` and a message saying the title is required

#### Scenario: Stored value carried over
- **WHEN** an issue stored before these rules has an ESC character in its title and it is marked done
- **THEN** the issue is marked done and its title is unchanged
