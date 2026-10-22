## 1. Schema

- [x] 1.1 In `internal/store/migrations/0001_initial.sql`, drop `waiting_on` and `owed_to` from `issues` and add `issue_people` after `people`, with its key and the `issue_people_person` index (design: `issue_people` with the role in the key); verify a database built from the file has the table, key and index with `sqlite3`

## 2. Store writes

- [x] 2.1 Add `personSet` (sorted, de-duplicated ids that marshal as a JSON array) and `PersonRef`; switch `NewIssue`, `IssuePatch`, `issueRow` and `Issue` to sets and people; load the sets in `loadIssueRow` and write their changes in `AddIssue` and `saveIssue`; verify it compiles, and `TestFieldListsMatchColumns` passes once it allows `waiting_on` and `owed_to` from `issue_people`
- [x] 2.2 Move the waiting rule onto the set in `applyIssueRules` and drop the two single-line checks; verify Waiting without a name, Waiting with a name, No longer waiting, Waiting on someone else and People to wait on for an open issue in `TestStatusRules`, rewritten on people
- [x] 2.3 Check the people who join a set as live people, re-raising `person_not_found` and `person_deleted` on `waiting_on` or `owed_to`; verify Owed to a person, Owed and waiting, Owed to and waiting on the same person, Owed to no one, Unknown person, Deleted person put on an issue, Deleted person kept and Person given twice in `TestPriorityPeopleAndDates`, rewritten on people
- [x] 2.4 Change Tab in a single-line value in `TestTextValues` to a person's name with a tab; verify it fails when single-line names stop being checked
- [x] 2.5 Rewrite the invariants in `invariants_test.go`: a waiting issue has `waiting_on` rows and no other issue does; verify `TestInvariantsUnderRandomWrites` passes, and fails when leaving `waiting` keeps the rows

## 3. Store reads

- [x] 3.1 Load people for a page of issues in one query ordered by `name_key`, as `labelsFor` loads labels, and for a single issue; verify Waiting on two people (order by name), which reads a single issue, and the people of a listed row in `TestListRowExtrasAndOrder`
- [x] 3.2 Make `person` a `query.ID` filter with `is` over `issue_people`; verify Person filter in `TestListIssueFilters`, Accented text rewritten without `person`, and the `person` rows of `query_fuzz_test.go` updated to ids

## 4. Purges and history

- [x] 4.1 Delete an issue's `issue_people` rows in `PurgeIssue`; verify Purging a deleted issue in `delete_test.go` with a person on issue 4
- [x] 4.2 In `PurgePerson`, take the person off every issue through `saveIssue`, a waiting issue left with no one becoming `open`, then erase the person; verify Purging a person on issues in `TestDeletePerson`, and Purging a person on an issue and Purged person's issues in `history_test.go`
- [x] 4.3 Verify Waiting on two people in `history_test.go`: the change records `waiting_on` as `[3, 5]`, and fails if the ids are stored unsorted or as a string

## 5. HTTP API

- [x] 5.1 Take `waiting_on` and `owed_to` as `[]int64` in the add body and `optional[[]int64]` in the patch, an empty array clearing as null does; answer people as `[{"id","name"}]`, always an array; send and read them in `Client`; verify People by id, Person by name in a body and Adding an issue in `TestIssueScenarios`, and `TestServicesAgree` with a person on an issue

## 6. Command line

- [x] 6.1 Make `--wait-on`, `--owed-to` and `wait --on` repeatable, each read with `personID`; on `edit`, one empty value clears and an empty value among others is a usage error; verify Add with flags, Add waiting, Waiting on two people and Owed to someone unknown in `TestAdd`, Waiting on two people (`wait`) in `TestStatusCommands`, and Owed to no one and the mixed empty value in `TestEdit`
- [x] 6.2 Resolve `list --person` with `personID` and `GetPerson`; verify Waiting on a person in `TestList`, and Missing id in a list and Waiting on someone by name in `TestPersonByNameAsByID`
- [x] 6.3 Print people as names joined with `, ` in rows and `show`, and as `waiting_on` and `owed_to` lists in `--json`; verify `TestJSONFields` and `TestShow`
- [x] 6.4 List the person's open and waiting issues, snoozed included, on `person show`, and carry them as `issues` with `--json`; verify What waits on a person in `TestPeople`, and that `TestPersonAsJSON` still holds

## 7. MCP

- [x] 7.1 Take `waiting_on` and `owed_to` as arrays of person ids in `add_todo` and `update_todo`, null or an empty list clearing in `update_todo`; in `add_todo`, set `status` to `waiting` when `waiting_on` is non-empty and `status` is absent, and say so in the `status` description; describe `person` as a person id in `list_todos`; verify Waiting on a person by id and Waiting without a status in `TestAddTodoScenarios`, Clearing with null in `TestUpdateTodoScenarios`, Two filters and Fields named in the description in `TestListTodosScenarios`
- [x] 7.2 Add to the instructions that `waiting_on` and `owed_to` take ids found with `list_people`; verify People rule sent in `server_test.go`, and that the instructions stay under 2 KB

## 8. Wrap up

- [x] 8.1 Update the README for people on issues, and mark the change on `docs/roadmap.md`; verify both read correctly
- [x] 8.2 Run `make check`; verify it passes
- [x] 8.3 Build the binary and use it on a scratch database: add people, wait on two, owe one, list by person, `person show`, purge a person a waiting issue depended on, and the same over HTTP and MCP; verify each answers as the specs say
