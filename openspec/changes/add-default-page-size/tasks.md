## 1. Default page size

- [ ] 1.1 Default `perPage` to 30 where a view is compiled, with `-1` for every match, and the view as applied showing the size used; refuse a JSON view's `perPage` of 0 and any below `-1`; verify the Default page size, Every match and Page size of 0 scenarios, the Large page scenario with `-1`, and that the rest of `make check` passes, moving tests that used `-1` as invalid to 0 or `-2` and fixing any that relied on every match
- [ ] 1.2 Refuse `--per-page 0`, and make `todos project show` ask for every issue in the project with `-1`; verify the Page size from a flag scenario with `--per-page 0`, and the existing `project show` test with more than 30 open issues in the project
- [ ] 1.3 Say a page holds 30 by default and `-1` gives every match in `--per-page`'s help and `list_todos`'s description, and let `list_todos`'s input schema take `-1` but not 0; verify both read correctly, and the input schema check in `internal/mcpserver`'s tests still passes

## 2. Wrap up

- [ ] 2.1 Mark the change on `docs/roadmap.md`; verify it reads correctly
- [ ] 2.2 Run `make check`; verify it passes
