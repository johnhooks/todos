## Context

`singleLine` (`internal/store/store.go`) trims a value and rejects `\r` and `\n`; it is the only check on titles, people, names, labels, reasons and the entry point. The source is only trimmed. Notes, descriptions and comment bodies are stored as given, except that a comment cannot be blank. `applyIssueRules` and `applyProjectRules` run on every update over the whole row, old values included. Text output is built in many places (`internal/cli/output.go` and about a dozen `Fprint` calls in other command files), mostly through `tabwriter`, where a tab ends a column.

## Goals / Non-Goals

**Goals:**
- One place in the store that decides what text is allowed, for single-line and multi-line values.
- Text output that is safe whatever is already in the database.

**Non-Goals:**
- Folding look-alike names together. `zero​width` and `zerowidth` stay two projects.
- Length limits, and search text in views (`harden-views`).

## Decisions

**Two helpers, `singleLine` and `multiLine`, with one rune check.** `singleLine` keeps its signature and adds: valid UTF-8, no rune in `unicode.Cc` (tab, DEL and C1 included), no U+2028 or U+2029, no bidirectional control (U+202A to U+202E, U+2066 to U+2069), and a required value is empty when every rune is whitespace or `unicode.Cf`. `multiLine(field, label, v, required)` turns `\r\n` into `\n`, then applies the same checks except that `\n` and `\t` are allowed. Notes, descriptions and comment bodies go through it; the source moves from `TrimSpace` to `singleLine`. A shared `badRune` keeps the lists from drifting. Alternative: strip bad characters instead of rejecting. Rejecting tells the caller, and silently changing captured text would make a title differ from its source.

**Messages say what is wrong without echoing the value.** For example `Title must be valid UTF-8.` and `Title cannot hold control characters.`, so the error itself never carries the bad bytes to a terminal.

**Only values a write sets are checked.** `applyIssueRules` and `applyProjectRules` get the old row; a field equal to its old value skips the new checks (the line-break check stays as it is). Without this, `todos done 4` would fail on an issue whose title was stored before the rules, leaving it stuck. No migration: the real database was reset this week, and the output escaping covers anything left.

**Escape at the edge of text output, not in the store.** A small `clean(s string) string` in `internal/cli` replaces control and bidirectional runes with Go-style escapes (`\x1b`, `‮`), keeping `\n` only where the printer allows several lines (notes and comments). Every stored value printed in text mode goes through it: titles, people, sources, labels, project names, link refs and URLs, notes, comments, and names quoted in messages built by the CLI. Wrapping the whole writer was considered, but tabs and line breaks there are the table's own structure, so the writer cannot tell a column from a value.

**JSON output is unchanged.** `encoding/json` already escapes control characters, and a client must get back the value that was stored.

## Risks / Trade-offs

- [A print site misses `clean`] → A test lists one hostile value per field and runs `list`, `show`, `labels`, `project list` and `project show`, checking no ESC or bidirectional rune reaches standard output.
- [`unicode.Cf` includes the zero-width joiner, used in emoji] → It only matters for required values; a title of only joiners is still empty, while a title with an emoji and its joiner is not.
- [Rejecting tabs in single-line values refuses some pasted titles] → The error says why, and the value can be pasted again without the tab.
