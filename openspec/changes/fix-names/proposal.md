## Why

Names are matched ignoring case only for ASCII letters. `Équipe` and `équipe` can both exist as projects, `Über` and `über` as two labels, and searching `CAFÉ` misses `Café meeting`, as does the person filter for `ZOË`. The CLI already refuses a project name that matches two projects, but the store still lets the clash happen. A project can also be named `2026` and then never be reached by name, because a number is always read as an id; worse, `--project 1` files the issue in project 1 when a project is named `1`. And a project named on the command line is looked up among live projects only, so naming a deleted project gives "does not exist" where its id gives the real answer, such as "is deleted" or "is not deleted".

## What Changes

- "Ignoring case" means for letters of any script: project and label names are unique that way, and search, the person filter and the `name` and `title` sorts fold case the same way.
- A project name SHALL NOT be only digits, so a whole number given for a project is always its id.
- A project named by name is found among live and deleted projects alike, and the command then behaves exactly as if given its id: the same conflict for a wrong state, and the same output for a deleted project.
- A project id that does not exist fails as not found everywhere, including `list --project`.
- A schema upgrade adds a folded key to project and label names. If two existing names fold to the same key, the upgrade fails and leaves the database unchanged.

Not in this change: the label filter, which still matches names as stored; Unicode normalisation (composed and decomposed accents stay distinct); folding of special cases such as `ß` and `SS`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `projects`: names unique ignoring case in any script and not all digits; name sort and search fold case in any script.
- `labels`: names unique ignoring case in any script.
- `todo-store`: search, the person filter and the title sort fold case in any script.
- `cli`: how a project given on the command line is resolved, live or deleted, and a missing project id in `list --project`.

## Impact

- `internal/store`: a case-folding function registered with the SQLite driver; a migration adding `name_key` to `projects` and `labels` with the unique constraint moved onto it; name checks, label lookups, search, person and sorts use the folded form; a store lookup of a project by name.
- `internal/cli`: project resolution goes through the store lookup; `list --project` checks the id exists.
- Existing databases are upgraded in place.
