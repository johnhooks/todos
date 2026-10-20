## 1. Schema

- [x] 1.1 Add a migration creating the `people` table, with folded keys for name, email and GitHub login and unique Linear and Slack ids, and adding `person_id` to `changes` with an index; verify the store's schema upgrade tests pass and `TestFieldListsMatchColumns` covers the new table
- [x] 1.2 Add `person` to the domains and `PersonNotFound`, `PersonDeleted`, `PersonNotDeleted` and `PersonExists` to `internal/errs/codes.go` and `Codes`, and `person` to the domains in `docs/errors.md`; verify `TestEveryCodeHasAStatus` passes

## 2. People

- [x] 2.1 Add `people.go` with `Person`, `NewPerson`, `PersonPatch`, the `People` interface, and creating and updating with the name and identity rules; verify the Creating a person, Identities and Updating a person scenarios in a new `internal/store/people_test.go`, each refusal checking its code and field
- [x] 2.2 Get a person by id, find one by name, and list people through a view with the fields, sorts, defaults and search the spec names; verify the Reading people scenarios, and that a missing person fails with `person_not_found`
- [x] 2.3 Delete, restore and purge people, keeping a deleted person's name and identities held; verify the Deleting a person and Deleted people scenarios, each refusal checking its code and field
- [x] 2.4 Verify a person's values follow `Text values` with one test: a name holding a tab rejected naming `name`, and notes with `\r\n` stored with `\n`

## 3. History

- [x] 3.1 Record person writes as `person_created`, `person_updated`, `person_deleted` and `person_restored`, read history by `person_id`, and erase a purged person's changes; verify the Setting a person's identity, A person's history and Purged person scenarios in `internal/store/history_test.go`

## 4. Wrap up

- [x] 4.1 Mark the change on `docs/roadmap.md`; verify it reads correctly
- [x] 4.2 Run `make check`; verify it passes
