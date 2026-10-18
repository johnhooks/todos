## 1. Pin today's behaviour

- [ ] 1.1 Add tests for the refusal order of each of the eight commands: a bad reason before bad input, bad input before a missing issue, a missing issue before a deleted one, and the comment commands' missing comment before the issue checks; verify they pass on the current code
- [ ] 1.2 Add tests that `AddLabel` of a label the issue has and `RemoveLabel` of one it lacks leave its updated time and history alone, and that `PurgeComment` moves the issue's updated time and records no changeset; verify they pass on the current code

## 2. The helper

- [ ] 2.1 Add the `IssueWrite<T>` type to `issue/types.ts` and write `IssueWrites` in `issue/application/issue-writes.ts`; verify with tests over the in-memory issue repository, recording history and frozen clock: a missing issue, a deleted one, `null` changes saving and recording nothing, `[]` saving only, changes saving and recording one changeset with the meta, and the result returned
- [ ] 2.2 Bind it as `issueTokens.writes` in the issue provider; verify the container returns one shared instance

## 3. Move the commands

- [ ] 3.1 Run `AddLabel` and `RemoveLabel` through `IssueWrites`, their constructors taking the label repository and the helper; verify the label tests and the tests from group 1 pass unchanged
- [ ] 3.2 Run `AddLink` and `RemoveLink` through it, keeping the home directory argument; verify the link tests and the tests from group 1 pass unchanged
- [ ] 3.3 Run `AddComment`, `DeleteComment`, `RestoreComment` and `PurgeComment` through it, the last three finding the comment before `run`; verify the comment tests and the tests from group 1 pass unchanged

## 4. Wrap up

- [ ] 4.1 Run `make check` and `pnpm coverage`; verify both pass, no existing test was edited beyond construction, and `IssueWrites` is fully covered
