## 1. Query

- [x] 1.1 Leave one copy of each default filter out of the filter and value counts in `checkLimits`; verify the Applied view at the limits passed back and Copies of a default filter scenarios in `query_test.go`, and that the existing limit tests pass

- [x] 1.2 Name `view` as the field for an empty key in `ParseView`, quoting the key as given; verify an empty key, alone and repeated, in `TestParseView`

## 2. Store

- [x] 2.1 Verify the Applied view at the limits passed back scenario against SQLite for issues and projects, and that `FuzzViews`' 100-filter seed passes

## 3. Wrap up

- [x] 3.1 Mark `fix-view-limit-defaults` done in `docs/roadmap.md`
- [x] 3.2 Run `make check`; verify it passes
