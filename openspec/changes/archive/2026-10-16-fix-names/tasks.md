## 1. Folding

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [x] 1.1 Add `fold` in `internal/store` using `unicode.SimpleFold`, and register it as a deterministic SQL function; verify a table of ASCII, accented, Greek and Cyrillic pairs folds equal exactly when `strings.EqualFold` does, and that `SELECT fold('ÉQUIPE')` on an opened store returns the folded form

## 2. Schema

- [x] 2.1 Add migration 0006 rebuilding `projects` and `labels` with `name_key NOT NULL UNIQUE` filled from `fold(name)`, keeping ids and data; verify the upgrade test keeps every row and that keys are filled
- [x] 2.2 Verify the Names that clash under the new rules scenario: a database with `Équipe` and `équipe` fails to open and its file is byte-for-byte unchanged

## 3. Store rules

- [x] 3.1 Write `name_key` on project create and rename, and check clashes by key; verify the Duplicate name with accents scenario, the existing Duplicate name, Renaming and Name held by a deleted project scenarios, and that an accented rename clash is rejected
- [x] 3.2 Reject names of only digits on create and rename; verify the Name of digits scenario, and that editing the status of a project already named `2026` still works
- [x] 3.3 Find, add and remove labels by key, and match the `labels` filter by key; verify the Same label, accented and Labels in another case scenarios, and that `unlabel` with another case removes it
- [x] 3.4 Fold search, `person` and the `title` and `name` sorts; verify the Accented text and Search with accents scenarios, and that the `title` sort ignores case, `alpha` before `Beta` and `éclair` beside `Éclair`
- [x] 3.5 Add `ProjectByName`; verify the Find by name scenario and not found for an unknown name

## 4. Command line

- [x] 4.1 Resolve projects through `ProjectByName`, dropping the list scan and its `deleted` parameter; verify the Deleted project by name and Wrong state by name scenarios, and that `project purge` and `restore` by name behave as by id
- [x] 4.2 Check the id in `list --project`; verify the Missing id in a list scenario, and that a deleted project's id still lists its issues
- [x] 4.3 Update `TestProjectByIDOrName`: the two-spelling setup now fails to create the second project, so test exact and other-case lookups of one project instead

## 5. Wrap up

- [x] 5.1 Run `make check`; verify it passes
