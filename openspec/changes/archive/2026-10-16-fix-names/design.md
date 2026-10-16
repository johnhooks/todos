## Context

`projects.name` and `labels.name` are `UNIQUE COLLATE NOCASE`, which folds ASCII only. The `person` filter compares with `COLLATE NOCASE`, both searches use `LIKE` (ASCII-insensitive), and the `title` and `name` sorts use `NOCASE`. Name clashes are checked with `name = ?` under that collation. The CLI resolves a project in `projectID` (`internal/cli/parse.go`): any positive integer is an id, and otherwise it lists live projects (or deleted ones, for restore and purge) and compares with `strings.EqualFold`. It now prefers an exact name and refuses an ambiguous one. A deleted project keeps its name, so names are unique across live and deleted projects. Migrations are plain SQL files run in order.

## Goals / Non-Goals

**Goals:**
- One folding rule, used for uniqueness, lookup, search, person and sorts, so no two places disagree about whether two names are the same.
- Uniqueness enforced by the database, not only by a check before insert.

**Non-Goals:**
- Ordering accented letters beside their base letter. The sorts compare folded text by code point, so `éclair` sorts after `Zulu`; a collation from `golang.org/x/text/collate` would be needed.
- Unicode normalisation (NFC vs NFD) and full case folding (`ß` vs `SS`, Turkish dotless i). Simple folding covers accented Latin, Greek and Cyrillic letters, which is what a personal list meets.

## Decisions

**Simple Unicode case folding, from the standard library.** `fold(s)` maps each rune to the smallest rune in its `unicode.SimpleFold` orbit, so two strings fold equal exactly when `strings.EqualFold` says they are equal. Full folding would need `golang.org/x/text/cases` for a handful of special cases; the standard library keeps the CLI's existing `EqualFold` and the store in agreement without a dependency.

**A `fold` SQL function registered with the driver, and stored key columns for uniqueness.** `modernc.org/sqlite` registers deterministic scalar functions for every connection (`RegisterDeterministicScalarFunction`), so queries can call `fold(...)` directly:
- search becomes `fold(i.title) LIKE ? OR fold(i.notes) LIKE ?`, with the pattern folded and escaped in Go;
- `person` becomes `fold(i.waiting_on) = ? OR fold(i.owed_to) = ?`;
- the `title` and `name` sorts order by `fold(...)`, then `id`, as now.

These are full scans either way, which is fine at personal scale. Uniqueness instead goes on stored columns, `projects.name_key` and `labels.name_key`, `NOT NULL UNIQUE`, written by the store on every insert and rename. An index on the expression `fold(name)` would also work, but then any tool without the function, such as the `sqlite3` shell, could not write to those tables; a stored column keeps the file usable elsewhere. The alternative of folded shadow columns for title, notes and people was rejected: four more columns kept in step on every write, for queries that scan anyway.

**Migration 0006 fills the keys with `fold`.** The function is registered before `Open`, so the SQL file can rebuild `projects` and `labels` with `name_key` and fill it with `fold(name)`. If two names fold alike, the insert into the new table fails on the unique constraint; the migration runs in one transaction, so the upgrade fails, the database is unchanged, and the log carries the constraint and table. The person sees the generic internal error. A friendlier message would need a Go pre-check tied to one migration; existing databases are personal and small, so the log is enough, and the fix is to rename one of the pair with the previous build.

**Clash checks use the key.** `applyProjectRules` checks `name_key = fold(?)` instead of `name = ?`, keeping its two messages (deleted holder, live holder). `AddLabel` inserts with `ON CONFLICT(name_key) DO NOTHING` and finds the label by key; `RemoveLabel` finds it by key. The first spelling stays the display name. The `labels` filter compares `l.name_key` with the folded values, so a filter for `über` finds issues labelled `Über`, as adding `über` gives them that label.

**Names of digits are rejected on create and on rename only.** `applyProjectRules` rejects a name of only ASCII digits when the name is new or changed, with `Project name cannot be only digits; it would be read as an id.` Checking only when the name changes lets an existing project named `2026`, if one exists, still have its status or dates edited; it stays reachable by id and can be renamed. The migration leaves such names alone rather than rename data without asking.

**The store finds a project by name.** `ProjectByName(ctx, name) (Project, error)` matches `name_key = fold(?)` among all projects, live and deleted, and returns not found otherwise. Because names are unique across both, there is at most one match, so `projectID` no longer lists projects, and the CLI's exact-match and ambiguity handling goes: it cannot happen once the database refuses the clash. `projectID` loses its `deleted` parameter; each command then gets the id and lets the store answer as it would for that id, which is what gives the same conflict and the same output for deleted projects.

**`list --project <id>` checks the id.** The CLI calls `GetProject` before building the filter, so a missing id is not found, as a missing name already is. A deleted project's id still lists its issues, as now.

## Risks / Trade-offs

- [An existing database with two names that differ only in non-ASCII case cannot be upgraded] → The upgrade fails without changing anything and logs which table clashed. It needs a rename with the previous build first.
- [`fold` must be registered before any connection is used] → It is registered once in the store package's `init`, beside the driver import, and a test opens a database and calls it.
- [Search now folds with a Go function per row] → Full scans already; a personal list is thousands of rows.
- [Composed and decomposed accents still differ] → Named as a non-goal; input from the keyboard and from copied titles is almost always composed.
