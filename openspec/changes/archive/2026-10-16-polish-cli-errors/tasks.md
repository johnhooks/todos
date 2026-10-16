## 1. JSON errors

Every test below with more than one case is a table run with `t.Run`.

- [x] 1.1 Pre-scan arguments for `--json` before cobra parses; verify the Flag error before --json scenario, and that `todos list --per-page x --json` and `todos relate 1 --blocks abc --json` print JSON
- [x] 1.2 Collect failures in `eachIssue`, `labelCmd` and `linkCmd` with their targets, and print them in `report` as text lines or one JSON object with `error` and `errors`; verify the Several failures as JSON scenario, that one failure prints exactly today's object, and that text output is unchanged
- [x] 1.3 Check `--reason` once in `PersistentPreRunE` through an exported store check; verify the Bad reason over several ids scenario

## 2. Help and the log

- [x] 2.1 Open the log file, create its directory and rotate it on the first write, with the stderr fallback there; verify the Nothing logged scenario and that the existing location, mode, rotation and fallback tests pass
- [x] 2.2 Skip the command log entry for help and `--version`; verify the Help not logged, Help creates nothing and Version without a database scenarios
- [x] 2.3 Make `help <unknown>` and `<unknown> --help` usage errors; verify the Help for an unknown command scenario and that `todos help list` still prints `list`'s help

## 3. Messages

- [x] 3.1 Rewrite pflag value errors by flag type in `SetFlagErrorFunc`; verify the Bad number in a flag scenario for an int flag, and that no message contains `strconv`
- [x] 3.2 Rewrite `--view` decode errors in `parseView`; verify the Empty view scenario, a syntax error, and a wrong type naming the JSON key and not a Go field
- [x] 3.3 Name `--page` and `--per-page` for the store's page errors, and fix the `--sort`, `--project` and extra-argument messages; verify the Page size from a flag scenario and a table of each message

## 4. relate and project show

- [x] 4.1 Parse kind flags as strings through `parseID`, reject a kind flag given twice, and reword their help; verify the Kind flag twice and Id zero in a kind flag scenarios, and that the help text names the direction
- [x] 4.2 List snoozed issues in `project show`; verify the Snoozed issues in a project scenario, in text and JSON

## 5. Wrap up

- [x] 5.1 Run `make check`; verify it passes
