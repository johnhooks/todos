## Context

See proposal.md for why. The relevant code today:

- **Schema:** `issues.waiting_on` and `issues.owed_to` are nullable text columns.
- **Store:**
  - `issueRow` is a comparable struct. `UpdateIssue` and `saveIssue` diff it against the old row through `fields()`, and `diffFields` compares the values with `!=`.
  - `applyIssueRules` checks both columns as single-line text and holds the waiting rule.
  - The `person` filter matches `fold(waiting_on)` or `fold(owed_to)` against a name.
  - `PurgeIssue` deletes each table that hangs off the purged issues in turn.
  - `PurgeProject` takes the project off its issues, recording an `issue_updated` change for each. This is the model for a person purge.
- **Command line:** `personID` in `internal/cli/parse.go` reads a person as an id or a name, live or deleted. `list --project` checks that the id exists before filtering. `project show` lists its issues through `ListIssues` with `PerPage: query.EveryMatch`.
- **HTTP API and MCP:** both carry the fields as strings, and `httpapi.Client` implements `store.Service`, so the command line works against a server too.

The schema is edited in place in `0001_initial.sql`, and local databases are recreated (see the roadmap's working rules).

## Goals / Non-Goals

**Goals:**
- One representation of an issue's people in every layer: ids in, people out (each with an id and a name).
- Keep the update path as it is: one comparable row, one diff and one `issue_updated` change per write.

**Non-Goals:**
- Filters on one role, such as `waiting_on` `is` a person. `person` covers both roles, as it does now.
- Adding or removing one person at a time.
- Showing a deleted person as deleted on an issue. The person's own record says so.
- Person identities, which belong to `add-person-identities`.

## Decisions

### `issue_people` with the role in the key

```sql
CREATE TABLE issue_people (
  issue_id  INTEGER NOT NULL REFERENCES issues(id),
  person_id INTEGER NOT NULL REFERENCES people(id),
  role      TEXT NOT NULL CHECK (role IN ('waiting_on','owed_to')),
  PRIMARY KEY (issue_id, role, person_id)
);
CREATE INDEX issue_people_person ON issue_people(person_id);
```

The table is created after `people`, and the two text columns leave `issues`.

- **The key:** it makes a person in a set unique, and it allows the same person in both roles.
- **The index:** it serves the `person` filter and a person purge.
- **No id column:** like `issue_labels`, a row is a fact about an issue, so the rule that ids are never reused has nothing to cover.

Alternative: two tables, `issue_waiting_on` and `issue_owed_to`. That doubles every query for no rule that differs between them.

### A set inside the comparable row

`issueRow` gains `WaitingOn` and `OwedTo` of type `personSet`, a string holding the sorted, de-duplicated ids (for example `"3,5"`). This keeps the struct comparable, so `row == old` and `diffFields` work unchanged.

- **Building one:** `newPersonSet([]int64)` sorts and de-duplicates. `ids()` gives the ids back.
- **In history:** `fields()` returns the set, or nil when it's empty. The set marshals to a JSON array of ids, so history records `[3, 5]`.
- **Loading:** `loadIssueRow` reads the sets from `issue_people`.
- **Saving:** `saveIssue` deletes the rows that left each set and inserts the ones that joined. It runs after the `UPDATE issues`, in the same transaction.

Alternative: keep the sets out of `issueRow` and diff them on the side. Every write path would then need a second comparison and a second set of fields merged into the change, and it would be easy to miss one.

### Rules in `applyIssueRules`, existence checked after

The waiting rule keeps its shape:
- a waiting row needs a non-empty `WaitingOn`;
- a non-empty `WaitingOn` given explicitly for another status fails with `invalid` naming `waiting_on`;
- any other status clears it.

`explicit.waitingOn` becomes "the caller gave a non-empty set". The single-line checks on the two fields go.

People are checked next to `checkParent` and `projectExists`, which already read the transaction. Only the ids that join a set are checked: each must be a live person. `person_not_found` and `person_deleted` are re-raised naming `waiting_on` or `owed_to`, the way `projectExists` re-raises for `project_id`. Ids already in the set are carried over unchecked, so a deleted person stays until purged.

### Types at the edges

| Layer | In | Out |
|---|---|---|
| store | `NewIssue.WaitingOn, OwedTo []int64`; `IssuePatch.WaitingOn, OwedTo *[]int64` (nil leaves it unchanged; a pointer to an empty slice clears it) | `Issue.WaitingOn, OwedTo []PersonRef{ID, Name}` |
| HTTP API | JSON arrays of numbers, in the strict body as `optional[[]int64]` | `[{"id":3,"name":"Sam Lee"}]`, always an array |
| MCP | the same arrays, `optional[[]int64]` in `update_todo` | the HTTP form |
| command line | repeatable string flags, each read by `personID` | names joined with `, ` in text; `--json` as the HTTP form, omitted when empty |

Reads load people for a page of issues in one query, as `labelsFor` loads labels. The query joins `people` and orders by `name_key`, which gives name order ignoring case in any script.

### The `person` filter by id

The `person` filter becomes `query.ID` with `is`. It matches `EXISTS (SELECT 1 FROM issue_people ip WHERE ip.issue_id = i.id AND ip.person_id = ?)`.

`list --person` resolves the person with `personID` and then calls `GetPerson`, so a missing id fails instead of listing nothing. This mirrors `--project`.

### Purge

- **Issue purge:** `PurgeIssue` adds `DELETE FROM issue_people WHERE issue_id IN (...)` before the issues go.
- **Person purge:** `PurgePerson` loads the row of each issue the person is on, live or deleted, and removes them from the sets. A `waiting` row left with no one becomes `open`, and the row is saved with `saveIssue`. That moves the issue's updated time and records one `issue_updated` change per issue, as `PurgeProject` does. The person's own changes and the person row go after that.

Changes that put the person on an issue stay in the issue's history, as a purged project's id stays in its issues' history. Ids are never reused, so a kept id never names someone else.

### Command line flags

- `--wait-on`, `--owed-to` and `wait --on` become `StringArrayVar`.
- On `add`, any `--wait-on` makes the issue waiting, as now.
- On `edit`, a single empty value gives an empty set, which clears. An empty value among others is a usage error, so `--owed-to Sam --owed-to ""` is never read as one of the two.
- `person show` lists `ListIssues` with `person` `is` the id and `snoozed` `is_any` true and false, every match, the same way `project show` lists its issues. `--json` prints `personDetailOut{personOut, issues}`.

### `add_todo` waits when given people to wait on

`add_todo` sets `status` to `waiting` when `waiting_on` is non-empty and `status` is absent, as `todos add --wait-on` does. Once `waiting_on` takes ids, an agent already has a lookup to get right, and this removes a second step. It's a default at the edge, not a store rule:
- An explicit status other than `waiting` still fails in the store, naming `waiting_on`.
- `update_todo` doesn't default, as `todos edit` doesn't.

## Risks / Trade-offs

- **[Many tests build issues waiting on a name such as `QA`]** They must create the person first. Each package's tests gain a small helper that adds a person and returns the id. Tests about a store rule stay in the store.
- **[An agent sends a name in `waiting_on`]** The strict body and the tool arguments refuse it as `invalid` naming the field. The tool description and the instructions say these fields take ids found with `list_people`.
- **[A team such as `QA` was text]** It must become a person to be waited on. That's allowed, since a person's name is any line that isn't only digits.
- **[A database made before this change]** It still opens at version 1 and fails at its first query that touches `issue_people`. The proposal says to recreate local databases.

## Migration Plan

1. Edit `0001_initial.sql` in place.
2. Move each local database aside, as was done for `squash-migrations`. Nothing real is stored yet.

Rollback is the previous commit, with its own fresh database.

## Tests

Each behaviour is tested in the layer that owns it (`docs/testing.md`):

- **Store:**
  - every `todo-store`, `people` and `history` scenario in the deltas;
  - the issue invariants, rewritten so a waiting issue has `waiting_on` rows and no other issue does;
  - `TestFieldListsMatchColumns`, allowing `waiting_on` and `owed_to` to come from `issue_people`.
- **Command line:** what it adds.
  - Repeatable flags, and names read through `personID`.
  - An unknown name, and the empty value given with others.
  - `list --person` with a missing id.
  - `person show` listing the person's issues.
  - Names in the text rows and the `--json` form.
  - Not tested again: the waiting rule and the deleted-person rule.
- **HTTP API:** the wire format. Arrays in and people out, an array that holds a name refused as `invalid`, and the empty arrays in a new issue. The client round-trip is covered by the existing service contract test, given a person.
- **MCP:**
  - the argument schemas taking arrays, and `update_todo`'s null and empty list clearing;
  - `add_todo` making an issue waiting from `waiting_on` alone;
  - the `person` filter by id in `list_todos`;
  - the instructions naming the rule.
  - Not tested: the store's `person_not_found`, which the store tests already cover.
