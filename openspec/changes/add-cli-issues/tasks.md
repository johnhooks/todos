## 1. Skeleton

Every test below with more than one case is a table (`name`, args, want exit code, checks) run with `t.Run`, driving `Execute` against a temporary `TODOS_DB`.

- [ ] 1.1 Add `github.com/spf13/cobra`; create `internal/cli` with `app`, the root command (`--json`, `--reason`, `--version`), lazy store open in `PersistentPreRunE`, and `Execute` returning an exit code; make `cmd/todos/main.go` call it; verify the Help, Unknown command and Version without a database scenarios
- [ ] 1.2 Add the error mapping (`usageError`, `SetFlagErrorFunc`, silenced cobra errors) and error printing in text and JSON, with the log path for internal errors; verify the Id not a number, Error as JSON and Internal failure scenarios, the last asserting the cause is not printed
- [ ] 1.3 Add id and date parsing and project resolution by id or name; verify `today`, `tomorrow`, a real date, the Unreadable date scenario, and a project found by id, by name in another case, and the Unknown project name scenario
- [ ] 1.4 Add the command log in `Execute`; verify the Logged command scenario, including a usage error logged with exit code 2

## 2. Issues

- [ ] 2.1 Add `output.go` with the JSON types and the text list and detail layouts; verify with a test that each JSON type's fields are snake_case and that unset optional fields are omitted
- [ ] 2.2 `todos add` with every flag and `--notes -`; verify the Add with flags, Add waiting and Sub-issue in a project scenarios, and the Reason recorded scenario through `History`
- [ ] 2.3 `todos list` with every filter; verify the Default list, Waiting on a person, Done today, Empty list and List as JSON scenarios, and `--deleted`, `--all` and `--label` given twice
- [ ] 2.4 `todos show`; verify the Show and Missing issue scenarios and a deleted issue shown as deleted
- [ ] 2.5 `todos edit`; verify the Clearing a due date and Nothing to change scenarios, `--priority none`, `--parent 0`, `--project ""`, and the Rejected write scenario
- [ ] 2.6 `todos done`, `drop`, `reopen` and `wait`; verify the Done, Several ids one missing and Wait without a person scenarios, and `reopen` clearing the closed time

## 3. Comments, labels and deleting

- [ ] 3.1 `todos comment` (with `-` for stdin), `label`, `unlabel` and `labels`; verify the Labelling and Label counts scenarios and a multi-line comment read from stdin
- [ ] 3.2 `todos rm`, `restore` and `purge`; verify the Delete and restore and Purge needs confirmation scenarios, and that `purge 4 --yes` removes it

## 4. Projects

- [ ] 4.1 `todos project add`, `list`, `show` and `edit`; verify the Project by name scenario, list counts, `--all` and `--deleted`, and an edit changing only the given field
- [ ] 4.2 `todos project rm`, `restore` and `purge`; verify restore and purge find a deleted project by name, and purge needs `--yes`

## 5. Wrap up

- [ ] 5.1 Update the README's usage section with a short example of the main commands; verify it names `--version`, not `-version`
- [ ] 5.2 Build the binary and run `add`, `list`, `show`, `done` and `list --json` against a scratch `TODOS_DB`; verify the output reads well and the log holds one `command` line per run
- [ ] 5.3 Run `go vet ./...` and `go test -race ./...`; verify both pass
