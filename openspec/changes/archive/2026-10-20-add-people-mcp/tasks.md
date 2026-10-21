## 1. Read time for people

- [x] 1.1 Add `PersonStale` to `internal/errs/codes.go` and `Codes`; verify `TestEveryCodeHasAStatus` passes
- [x] 1.2 Add `IfUpdatedAt` to `store.PersonPatch`, checked before anything changes as an issue's is; verify the Person changed since it was read and Person unchanged since it was read scenarios in `internal/store/people_test.go`
- [x] 1.3 Take `if_updated_at` in the person patch body and send it from the client; verify Stale person patch in `TestPeopleRoutes`, and a stale person update refused alike by the store and the client in `TestServicesAgree`

## 2. Tools

- [x] 2.1 Add `store.People` to `mcpserver.Service`, and `internal/mcpserver/people.go` with `personResult`, its page, and `peopleFields` building `list_people`'s description and schema; verify it compiles
- [x] 2.2 Add `list_people`; verify the Everyone and Someone by email scenarios, a filter on each field the description names, and A person without private notes against `GET /api/people`, in a new `internal/mcpserver/people_test.go`
- [x] 2.3 Add `add_person` and `update_person` with strict arguments, null clearing an identity or the notes and refused for `name`, `id` and `if_updated_at`, and `if_updated_at` required when `notes` is given; verify the Seeding from a roster, Email already held, Private notes not taken, Filling in an id, Notes from the version read, Notes changed since they were read, Notes without a read time, Clearing an identity and Null name scenarios
- [x] 2.4 Register the three tools; verify `TestServingScenarios` "tool list" names all nine and "annotations" marks `list_people` read-only, `add_person` not destructive and `update_person` destructive

## 3. Instructions

- [x] 3.1 Add the people rule to the instructions; verify People rule sent in `TestServingScenarios`, and that the instructions stay under 2 KB

## 4. Wrap up

- [x] 4.1 Add the people tools to the README's MCP section, and `if_updated_at` on a person patch; mark the change on `docs/roadmap.md`; verify both read correctly
- [x] 4.2 Run `make check`; verify it passes
