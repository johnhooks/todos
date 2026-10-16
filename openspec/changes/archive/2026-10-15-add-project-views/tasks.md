## 1. Store

Every test below with more than one case is a table (`name`, inputs, `wantErr error`) run with `t.Run`, checking errors with `errors.Is`.

- [x] 1.1 Add `projectView` to `views.go` with the fields, sorts, defaults and search from the spec; verify the Unknown field scenario and that `target_on` `is` null returns only undated projects
- [x] 1.2 Change `ListProjects` to take a view and return a page, and remove `ListDeletedProjects`; verify the Default list, Every status, Same target date, Search and Paged scenarios, and that a page past the end returns no projects with the same total
- [x] 1.3 Make `deleted` `is` true drop the defaults; verify the Hidden from the list and Listing deleted projects scenarios, and change the newest-first deleted test to the default order
- [x] 1.4 Move the remaining callers in the store tests, invariants and log tests to views; verify `list_deleted_projects` no longer appears in the log test and `list_projects` still logs its outcome

## 2. Command line

- [x] 2.1 Share the sort, page and `--view` flags between `list` and `project list` through one helper, and make `printPage` generic over the item with its row printer and noun; verify the existing `list` tests pass unchanged
- [x] 2.2 Build the view in `project list` from `--status`, `--all`, `--deleted` and `--text`, recording the flag behind each filter, and add the sort, page and `--view` flags; verify the Sorted and paged projects, Project view and flags together and Bad sort flag scenarios, and that `--status archived` names `--status`
- [x] 2.3 Print the project page as JSON; verify the List as JSON and Project list as JSON scenarios
- [x] 2.4 Build views in the project-name lookup; verify a done project and a deleted project are still found by name

## 3. Wrap up

- [x] 3.1 Mark the `add-project-views` row in `docs/roadmap.md` done
- [x] 3.2 Run `make check`; verify it passes
