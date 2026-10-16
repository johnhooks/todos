## Context

- **How errors print.** `app.report` prints one error and picks the exit code. Commands over several ids, such as `eachIssue` and `labelCmd`, print each failure with `printStoreError` as it happens and return `errReported`.
- **How `--json` is read.** `--json` is a persistent cobra flag, so `a.json` is set only if pflag reaches it. pflag stops at the first bad flag, and `SetFlagErrorFunc` wraps that error as a usage error.
- **How the log opens.** `cmd/todos/main.go` calls `logging.Open` before parsing arguments. That runs `MkdirAll` and creates `todos.log`. The command log entry is written for every run, help included.
- **How `relate` reads its kind flags.** It counts kind flags with `Changed`, which is true once however many times a flag is given. Its ids come from `Int64Var`, which never goes through `parseID`.
- **How `project show` lists issues.** It lists with only a `project_id` filter, so the view's "not snoozed" default hides snoozed issues.

## Goals / Non-Goals

**Goals:**
- One rule for when an error is JSON, and one JSON shape for any number of failures.

**Non-Goals:**
- Changing the store's error messages for views. The view keys (`perPage`, `search`) are right for `--view` and the MCP server. Only the CLI translates them when a flag built the view.
- Changing text output for several failures, which stays one line per failure.
- `--reason` on read commands, the comment text that starts with `-`, and other wording questions that daily use will settle.

## Decisions

**Pre-scan `argv` for `--json`.** Before cobra runs, `run` sets `a.json` if any argument before a lone `--` is `--json` or `--json=true`. pflag cannot report a flag it never reached, and changing the parse order would mean taking over cobra's parsing. A value that happens to be the literal `--json`, as in `todos add --notes --json`, is already a flag to pflag, so the scan agrees with it.

**Collect failures instead of printing them as they come.** `eachIssue`, `labelCmd` and, once it exists, the link builder add each failure, with its target, to a list on `app`. `report` prints them: as text, one line each in order, as now; as JSON, one object with `error` set to the first and `errors` holding all of them. The `errors` key appears only when more than one failure happened. That keeps the single-failure object exactly as it is today, so existing callers and tests keep working. `target` is the argument as given, a string, because labels and links are not ids.

**Check `--reason` once in `PersistentPreRunE`.** It uses the same single-line rule the store applies, through an exported check in `store`, so the rule stays in one place. The store still checks it on every write for callers other than the CLI.

**Open the log file on the first write.** `logging.Open` returns a logger over a writer that creates the directory and the file, and rotates it, on its first `Write`. The fallback to stderr moves there too, so its warning comes before the entry that could not be written. `run` skips the command log entry when the command was help or `--version`: `cmd.Name() == "help"`, the help flag set, or the version flag set. With nothing written, nothing is created. This keeps `main` as it is, and every entry still goes to the same file.

**Help for an unknown command is a usage error.**
- Cobra's default help command prints the root help for an unknown topic. It is replaced by one that resolves the topic with `root.Find` and returns `unknownCommand` when that fails.
- For `todos <name> --help`, cobra treats the name as an argument of the root and shows help before `RunE` runs. The root's help function checks for leftover arguments and returns the same usage error.

**Rewrite flag errors at the boundary.**
- **Bad flag values.** `SetFlagErrorFunc` maps pflag's `invalid argument "x" for "--per-page" flag: strconv.ParseInt...` to `--per-page must be a whole number`, using the flag's type: int, bool or string slice. An unknown flag stays `unknown flag --bogus`.
- **The `--view` value.** `parseView` maps an empty value to `--view is empty` and a JSON syntax error to `--view is not valid JSON`. A type error becomes `--view: "search" must be a string`, using the JSON key the user typed. It never shows the Go field name.
- **Paging values.** `flagError`, which already names the flag for filters, also covers the page values the store rejects, `page` and `perPage`, so they are reported as `--page` and `--per-page`.
- **Other messages.** `This list cannot be sorted by ""` becomes `--sort needs a field`. `--project` with an empty or bad value names `--project` and says it takes a project id or name. cobra's `unknown command "extra" for "todos list"` from `NoArgs` becomes `list takes no arguments`.

**`relate` kind flags are strings parsed by `parseID`.** That gives one rule and one message for every id. A flag given twice is caught by counting occurrences in `argv` for each kind flag: pflag keeps only the last value, so this has to be checked before parsing. The flag help reads `--blocks <id>   this issue blocks <id>`, and the same for the others. `--duplicate-of` says the issue is dropped when it is not closed, which covers waiting issues too.

**`project show` asks for snoozed issues too.** It adds `snoozed` `isAny` `[true, false]` to the view. Issue rows already show `snoozed until` in their details, so no new marker is needed in text. In JSON, each issue's `snoozed_until` already says so.

**Overlap with `add-cli-links`.** Both changes modify the cli spec's JSON output requirement: `add-cli-links` adds the link array shape. Whichever is archived second must merge the other's text into its delta first. The `errors` array also covers `link` and `unlink`, which report several failures the same way.

## Risks / Trade-offs

- [The `argv` pre-scan disagrees with pflag on a value that is literally `--json`] → Such a value is already parsed as a flag by pflag, so the two agree. A note on the scan says so.
- [Callers that read several JSON lines from standard error] → None exist. The single-failure object is unchanged.
- [A lazily opened log hides an unwritable log directory until the first entry] → The first entry falls back to stderr as before, with the same warning.
