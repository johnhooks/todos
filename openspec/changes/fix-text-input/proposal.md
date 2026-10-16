## Why

Titles, people and notes are captured from pull requests, Slack threads and tickets, and soon from agents through the MCP write tools, so stored text is untrusted. Today the store only rejects line breaks in single-line fields. A title holding a terminal escape is stored and printed raw, so it can erase its own row in `todos list` or set the window title. A tab moves the rest of a title into the details column, where it reads as a real due date or person. Invalid UTF-8 is stored, then reads back changed through JSON, so a client that writes a title back alters it. A title made only of zero-width characters counts as non-empty. The issue source accepts line breaks, unlike every other single-line field.

## What Changes

- Every text value the store keeps SHALL be valid UTF-8; invalid UTF-8 is rejected as `invalid`, naming the field.
- Single-line values (issue title, waiting on, owed to, source; project name; label name; reason and entry point) reject control characters, including tab, DEL and the C1 range, the line and paragraph separators U+2028 and U+2029, and bidirectional embedding, override and isolate characters.
- The issue source becomes a single trimmed line like the other single-line fields.
- Multi-line values (issue notes, project description, comment body) keep line breaks and tabs, store `\r\n` as `\n`, and reject every other control character and the bidirectional controls above.
- A required value made only of whitespace and invisible formatting characters (zero-width space, joiners, byte order mark) counts as empty and is rejected as required.
- The checks apply to the values a write sets. Values already stored and carried over unchanged are not re-checked, so existing rows stay editable.
- Text output escapes any control or bidirectional character it is about to print, as a visible `\x1b` or `‮` style escape, so rows stored before this change cannot drive the terminal. JSON output is unchanged.

Not in this change: telling apart names that look the same but differ by an invisible character, length limits, and search text in views (`harden-views`). Control characters in link input are covered by `add-cli-links`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `todo-store`: a rule for every stored text value (UTF-8, single-line and multi-line character rules, invisible-only values as empty, checks on values a write sets), and the issue source as a single line.
- `cli`: text output escapes control and bidirectional characters.

## Impact

- `internal/store`: one text-checking helper for single-line values replacing `singleLine`'s line-break check, a multi-line helper for notes, descriptions and comments, the source check in `applyIssueRules`, and skipping the check for values carried over unchanged.
- `internal/cli`: an escaping step for stored values in text output.
- `internal/cli/fuzz_test.go`, if still present: its invalid-UTF-8 skip goes and its expectations follow the new rules.
- No migration and no new dependencies.
