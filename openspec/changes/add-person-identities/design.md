## Context

See proposal.md for why. The relevant code today:

- **Schema:** `people` holds `email` and `email_key`, `github` and `github_key`, and `linear_id` and `slack_id`, each `UNIQUE`. The keys hold the folded value, so email and GitHub match ignoring case.
- **Rules:** `applyPersonRules` walks a slice of the four services, each with its field name, label, normaliser and expected form. Only a changed value is checked. It then refuses a value another person holds, with a message saying whether that person is deleted.
- **Diffing:** `personRow` is comparable, and `UpdatePerson` diffs it through `fields()`, as issues do.
- **People view:** each identity is a `Nullable` `is` filter on its key column, with an `Encode` giving the stored form (`@SamLee` becomes `samlee`). Search reads `email_key`.
- **Other layers:** the command line, the HTTP API, the client and MCP all carry each identity as one string.

This change comes after `add-issue-people`, which edits some of the same requirements. Its deltas are written over that change's text, so it is applied and archived second, and those requirements are rebuilt from the main specs first (task 1.1). The schema is edited in place in `0001_initial.sql`, and local databases are recreated.

## Goals / Non-Goals

**Goals:**
- Any number of values per service, with each value still naming one person.
- One description of each service in the store, used by the rules, the writes, the view and search.

**Non-Goals:**
- A primary email or login. Lists have no first value beyond their order.
- A new service. The table makes one cheap, but none is added here.
- An `identities` field in the API. The user chose one list per service.

## Decisions

### `person_identities`, unique by service and key

```sql
CREATE TABLE person_identities (
  person_id INTEGER NOT NULL REFERENCES people(id),
  service   TEXT NOT NULL CHECK (service IN ('email','github','linear','slack')),
  value     TEXT NOT NULL,
  value_key TEXT NOT NULL,
  PRIMARY KEY (service, value_key)
);
CREATE INDEX person_identities_person ON person_identities(person_id, service);
```

- **Placement:** the table is created after `people`. The six identity columns leave `people`.
- **The key:** it is the rule that a value names one person in its service, deleted people included. A deleted person keeps their rows until purged, so the rule holds without a filter. The store checks first, to give its message.
- **`value_key`:**
  - email and GitHub: the folded value;
  - Linear and Slack: the stored value, which is already lowercase or capitals.
- **Service names:** the table names the services (`linear`, `slack`). The API's field names (`linear_id`, `slack_id`) stay at the edges.

Alternative: a JSON array column for each service. That needs the same uniqueness rule across rows, which SQLite can't index on an array.

### One table of services

A package-level slice describes each service. Each entry has:
- its field name and its name in the table;
- the label used in messages, and the expected form;
- `normal`, which validates a value and returns its stored form, as today;
- `key`, which gives the stored key of a value as written. This is today's view `Encode`: `@SamLee` gives `samlee`.

`applyPersonRules`, the writes, the people view and search all range over this slice, so a fifth service would mean one more entry.

### Lists inside the comparable row

`personRow` gains four `identityList` fields. Each holds the stored values joined by `\n`, ordered by key; a value is single-line, so it can't hold `\n`. This keeps `row == old` and `diffFields` working.

`fields()` returns each list, or nil when it's empty. The list marshals to a JSON array, so history records `["samlee"]`.

The rules turn the given strings into a list:
- **A value as stored:** a value given exactly as the person holds it is kept unchecked, as a stored value carried over unchanged is today.
- **Any other value:** it is checked as a single line and normalised. A key already seen in the list is dropped, so the first spelling wins. When the person already holds the key, the new spelling replaces the stored one.
- **Joining keys:** each key new to the person must not be held by another person, or the write fails with `person_exists` and today's messages.

So changing only the case of an email stores the new spelling, and history records the change to `email`.

### Writes and reads

- **Writes:** `CreatePerson` inserts every value. `UpdatePerson` updates `people`, then deletes the values that left each list before inserting the ones that joined. A new spelling leaves and joins under the same key, so the deletes must come first. `PurgePerson` deletes the person's identities before the person.
- **Reads:** a page of people loads its identities in one query, ordered by person, service and key, the way issues load labels. A single person loads the same way.

### View and search

Each identity filter keeps its name, `is`, and nullability, but becomes a `Where`:
- `is` a value matches `EXISTS (SELECT 1 FROM person_identities pi WHERE pi.person_id = p.id AND pi.service = ? AND pi.value_key = ?)`, with the value encoded by the service's `key`.
- `is` null matches `NOT EXISTS` over the service.

Search replaces `p.email_key LIKE ?` with the same `EXISTS` over emails, using `LIKE` on `value_key`.

### Types at the edges

| Layer | In | Out |
|---|---|---|
| store | `NewPerson.Emails, GitHubLogins, LinearIDs, SlackIDs []string`; `PersonPatch` the same as `*[]string` (nil leaves it unchanged; a pointer to an empty slice clears it) | `Person` with the four lists |
| HTTP API | JSON arrays of strings: `[]string` in the create body, `optional[[]string]` in the patch | arrays, always present |
| MCP | the same arrays | the HTTP form, without `private_notes` |
| command line | `StringArrayVar` for `--email`, `--github`, `--linear-id`, `--slack-id` | joined with `, ` in rows and `person show`; lists in `--json`, omitted when empty |

### The read time for identities over MCP

`update_person` already requires `if_updated_at` when notes are given. It now requires it when any of the four identity arguments is present, null included. An agent replaces the whole list. Without the read time, an id that another session added since the agent's read would be dropped without a word. The agent has `updated_at` from the `list_people` lookup the instructions already ask for. A name change still doesn't need it.

### Command line edit

This follows `add-issue-people`'s flags. A single empty value clears the service, and an empty value among others is a usage error. `person list` keeps its columns, EMAIL, GITHUB and SLACK, with lists joined by `, `.

## Risks / Trade-offs

- **[A stale copy of `add-issue-people`'s text]** Six requirements here carry that change's text. Archived before it, this change would make the main specs describe issue people before the code holds them. Archived after it was revised during apply, the copies would undo those revisions without a warning. → Task 1.1 waits for `add-issue-people` to be archived and rebuilds the six from the main specs.
- **[An agent sends a string where a list is now expected]** The strict body and the tool arguments refuse it as `invalid`, naming the field. The tool descriptions say each identity is a list.
- **[A wide row in `person list` for someone with many emails]** The text output is a summary; `person show` and `--json` give every value.

## Migration Plan

1. Edit `0001_initial.sql` in place.
2. Move each local database aside. Nothing real is stored yet.

Rollback is the previous commit, with its own fresh database.

## Tests

Each behaviour is tested in the layer that owns it (`docs/testing.md`):

- **Store:**
  - every `people` scenario in the delta. The existing identity tests (`TestIdentities`, `TestUpdatePerson`, `TestPersonView`, `TestDeletedPeople`) are rewritten on lists, and gain Two emails, One login given twice, Adding a second email, Respelling an email, Find by a second email and No identity in a service.
  - Setting a person's identity in `history_test.go`.
  - `TestFieldListsMatchColumns`, allowing the four fields to come from `person_identities`.
  - `TestServicesAgree`, with a person holding two emails, for the client round-trip.
- **Command line:** what it adds.
  - Repeated flags and the joined output (Two emails).
  - Clearing with one empty value, and the mixed empty value as a usage error.
  - Person as JSON with a list.
  - Not tested again: the identity rules.
- **HTTP API:** the wire format. A second email, An identity as a string, Clearing a person's identity with both null and `[]`, and Adding a person with arrays.
- **MCP:**
  - the argument schemas taking arrays: Seeding from a roster and Email already held, the latter kept because it exists today;
  - Filling in an id with its read time, Ids without a read time, and Clearing an identity;
  - People rule sent.
