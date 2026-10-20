## 1. HTTP API

- [ ] 1.1 Add the person JSON form to `internal/httpapi/json.go` and the person bodies to `decode.go`, null clearing an identity or the notes in a patch and refused for `name`; verify `TestRecordsSurviveTheirJSON` round-trips a person with every field set and names its keys
- [ ] 1.2 Add `internal/httpapi/people.go` with the people routes, registered in `server.go`; verify `TestPeopleRoutes` in a new `people_test.go` covers each route's status and the Adding a person, Clearing a person's identity and other-query-parameter cases
- [ ] 1.3 Add the client's people methods; verify they compile against `store.People`

## 2. Service

- [ ] 2.1 Embed `People` in `store.Service` and drop the exemption from `TestServiceHasEveryOperation`; add people steps to `TestServicesAgree`, one refused with `person_exists`; verify `go test ./internal/store ./internal/httpapi` passes against both the store and the client

## 3. Command line

- [ ] 3.1 Add `internal/cli/people.go` with `person add`, `list`, `show`, `edit`, `rm`, `restore` and `purge`, `personOut`, the rows and detail, `personID` and `personLister`, and register `person` in the root; verify the People scenarios in a new `internal/cli/people_test.go`
- [ ] 3.2 Verify the Naming a person scenarios, by name against by id as `TestProjectByNameAsByID` does, and Person as JSON

## 4. Wrap up

- [ ] 4.1 Add the person commands and routes to the README, and mark the change on `docs/roadmap.md`; verify both read correctly
- [ ] 4.2 Run `make check`, which runs the command line's tests against a server as well; verify it passes
