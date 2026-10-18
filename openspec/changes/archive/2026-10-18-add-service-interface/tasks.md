## 1. The interface

- [x] 1.1 Declare `Service` in `internal/store/service.go` with the 27 operations, their signatures as `*Store` declares them, and `var _ Service = (*Store)(nil)`; verify `go build ./...` and `go vet ./...` pass
- [x] 1.2 Add a test that lists `*Store`'s exported methods by reflection, apart from `Close`, and fails naming any that `Service` lacks; verify it passes, and fails when a method is left out of `Service`

## 2. The command line

- [x] 2.1 Make `app.store` a `store.Service` with a close function beside it, set together in `app.open`, and close only what was opened at the end of a run; verify the CLI tests pass unchanged, including help and `--version` creating no database
- [x] 2.2 Change the helpers that take the store (`eachIssue`, `changeRelation`, `projectID`, the label, link and delete commands, the listers) and the command wiring to `store.Service` and method expressions on it; verify `grep` finds `*store.Store` in `internal/cli` only in `app.open` and in the tests' own setup

## 3. Wrap up

- [x] 3.1 Run `make check`; verify it passes and no existing test was edited
