## 1. Store

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [ ] 1.1 Add the shared rune check and extend `singleLine` with valid UTF-8, control, separator and bidirectional checks, and invisible-only values as empty; verify a table covering ESC, tab, DEL, U+0085, U+2028, U+202E, U+200B alone, `FF FE`, and an emoji with a joiner that is accepted
- [ ] 1.2 Add `multiLine` and use it for notes, descriptions and comment bodies; verify the Tabs and line breaks in notes and Escape sequence in a comment scenarios
- [ ] 1.3 Check the source with `singleLine`; verify the Source on one line scenario and that a source is still trimmed
- [ ] 1.4 Skip the new checks for values carried over unchanged in `applyIssueRules` and `applyProjectRules`; verify the Stored value carried over scenario with a row written by SQL
- [ ] 1.5 Verify the Invalid UTF-8, Escape sequence in a title, Tab in a single-line value, Right-to-left override and Only invisible characters scenarios, and the same rules for labels, reasons and project descriptions

## 2. Command line

- [ ] 2.1 Add `clean` and run every stored value printed in text mode through it; verify the Escape stored before the rules scenario and a table of one hostile value per field across `list`, `show`, `labels`, `project list` and `project show`
- [ ] 2.2 Verify the JSON unchanged scenario
- [ ] 2.3 If `internal/cli/fuzz_test.go` is present, remove its invalid-UTF-8 skip and update its expectations to the new rules; verify the saved corpus passes and a 60-second `FuzzFreeText` run finds nothing

## 3. Wrap up

- [ ] 3.1 Run `make check`; verify it passes
