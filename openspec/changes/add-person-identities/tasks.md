## 1. Schema

- [ ] 1.1 Once `add-issue-people` is archived, rebuild the six requirements this change carries from it on the main specs' text, keeping only this change's edits: Change kinds in `history`, People and JSON output in `cli`, Request bodies and Responses in `http-api`, and Instructions in `mcp`; verify `openspec list` no longer shows `add-issue-people`, and a diff of each rebuilt requirement against its main spec shows only this change's edits
- [ ] 1.2 In `internal/store/migrations/0001_initial.sql`, drop the six identity columns from `people` and add `person_identities` after it, with its key and the `person_identities_person` index (design: unique by service and key); verify a database built from the file has the table, key and index with `sqlite3`

## 2. Store

- [ ] 2.1 Add the package-level table of services (field, table name, label, form, `normal`, `key`), with `key` taken from today's view `Encode`; verify it compiles
- [ ] 2.2 Add `identityList`, and switch `NewPerson`, `PersonPatch`, `personRow` and `Person` to the four lists; build lists in `applyPersonRules` (keep a value given as stored unchecked; check and normalise the rest, a new spelling of a held key replacing the stored one; de-duplicate; refuse values held by others with today's messages); write the leaving and joining rows in `CreatePerson` and `UpdatePerson`, deleting before inserting; delete them in `PurgePerson`; verify the Identities scenarios, including Two emails and One login given twice, in `TestIdentities`, and Clearing an identity, Adding a second email and Respelling an email in `TestUpdatePerson`
- [ ] 2.3 Load identities for a page of people in one query and for a single person; verify New person and `TestFindPerson` read the lists
- [ ] 2.4 Make each identity filter a `Where` over `person_identities` (a value, or null for none), and search over emails; verify Find by an identity, Find by a second email, No identity in a service and Search in notes in `TestPersonView`, and Identity held by a deleted person in `TestDeletedPeople`
- [ ] 2.5 Verify Setting a person's identity in `history_test.go` records `github` as `["samlee"]`, and `TestFieldListsMatchColumns` passes once it allows the four fields from `person_identities`

## 3. HTTP API

- [ ] 3.1 Take the four identities as `[]string` in the create body and `optional[[]string]` in the patch, an empty array clearing as null does; answer them as arrays; send and read them in `Client`; verify A second email, An identity as a string and Clearing a person's identity in `TestPeopleRoutes`, Adding a person in the response scenarios, and `TestServicesAgree` with a person holding two emails

## 4. Command line

- [ ] 4.1 Make `--email`, `--github`, `--linear-id` and `--slack-id` repeatable on `person add` and `person edit`; on `edit`, one empty value clears and an empty value among others is a usage error; verify Adding a person, Two emails and Clearing an identity in `TestPeople`, and the mixed empty value
- [ ] 4.2 Print lists joined with `, ` in `person list` and `person show`, and as lists in `--json`; verify Person as JSON in `TestPersonAsJSON` and Finding someone by an identity in `TestPeople`

## 5. MCP

- [ ] 5.1 Take the four identities as arrays of strings in `add_person` and `update_person`, null or an empty list clearing in `update_person`, and require `if_updated_at` when any is present; verify Seeding from a roster and Email already held in `TestAddPersonScenarios`, and Filling in an id, Ids without a read time and Clearing an identity in `TestUpdatePersonScenarios`
- [ ] 5.2 Change the people rule in the instructions to pass the service's whole list and the read time when adding an id; verify People rule sent in `server_test.go`, and that the instructions stay under 2 KB

## 6. Wrap up

- [ ] 6.1 Update the README's people sections for lists, and mark the change on `docs/roadmap.md`; verify both read correctly
- [ ] 6.2 Run `make check`; verify it passes
- [ ] 6.3 Build the binary and use it on a scratch database: add a person with two emails, find them by the second, clear their GitHub logins, refuse an email another person holds, and do the same over HTTP and MCP (with and without a read time); verify each answers as the specs say
