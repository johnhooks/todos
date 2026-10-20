## Context

See proposal.md for why, and the specs for the behaviour. Projects are the closest record: a `name_key` column holding the folded name for uniqueness in any script, soft delete with restore and purge, a view with fixed fields, and history in the `changes` table, which names its record in `issue_id`, `project_id` or `comment_id`. `store.Service` embeds one interface per kind of record, and `httpapi.Client` implements all of them.

## Decisions

### A record shaped like a project

A `people` table with `name` and `name_key`, the four identities, `notes`, `created_at`, `updated_at` and `deleted_at`, ids never reused. A new `people.go` holds `Person`, `NewPerson`, `PersonPatch` and the `People` interface: create, get, find by name, list, update, delete, restore, purge. One file for the kind of record, as the store keeps its others.

### Identities stored normalised, matched by key

Email and GitHub login are stored as written, a GitHub login's `@` dropped, with folded `email_key` and `github_key` columns unique like `name_key`. A Linear id is stored in lowercase and a Slack id in capitals, each unique as stored. SQLite allows many nulls in a unique column, so a person without an identity holds nothing. The format checks are light, enough to catch a value pasted into the wrong field; the ids come from the services through an agent, not typed by hand.

### Not in `store.Service` yet

`People` stays out of `Service` until `add-people-commands` gives it HTTP routes, since every `Service` must be implemented by the HTTP client. Until then only the store has it. The interface sits in `service.go` beside the others, and `TestServiceHasEveryOperation` leaves its methods out until it joins.

History is shared, though: a `Change` gains `PersonID`, and the HTTP API's change JSON carries it as `person_id`, so the client keeps reading every field of a change back, as `TestRecordsSurviveTheirJSON` requires.

### Codes in the `person` domain

`person` joins the domains in `internal/errs`, with `person_not_found`, `person_deleted`, `person_not_deleted` and `person_exists`, as `docs/errors.md` describes adding a domain. A name and each identity share `person_exists`, naming the field, as `project_exists` names `name`: a client does the same thing whichever value is taken, choosing another or finding the person who holds it, and the field says which. Every kind already has an HTTP status, so `httpapi` needs no change, and `TestEveryCodeHasAStatus` fails if one is missing.

Alternative: a code per identity, such as `person_email_exists`. It would add four codes no client would branch on differently.

### History by `person_id`

A new migration adds `person_id` to `changes` with an index, beside the `people` table. Person writes record `person_created`, `person_updated`, `person_deleted` and `person_restored`, the history view takes `person_id`, and a purge erases the person's changes, as for a project.

## Risks / Trade-offs

- [A person record nothing uses yet] → It is the first of four changes; issues point at people in `link-issues-to-people`, which replaces the text columns as if people had been there from the start.
- [An identity format the checks refuse] → They follow the services' published forms; a refusal names the field, and the rule is one function to loosen.

## Tests

Following `docs/testing.md`, the store owns every rule here, so every test is in `internal/store`, against a real database:

- `people_test.go`: the scenarios of `people`, each refusal checking its code and field.
- `history_test.go`: the person scenarios of `history`, and `TestFieldListsMatchColumns` covering the new table.
- One test that a person's values follow `Text values`, a single-line value with a tab and notes with `\r\n`; the rules themselves are tested once already.
- Nothing above the store: no command, route or tool reaches people yet.
