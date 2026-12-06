# Command line

`todos --help` lists the commands and `todos <command> --help` their flags.
`todos --version` prints the version.

## Issues

```shell
todos add "Reply on ABC-123" --due tomorrow --owed-to "sam lee" -p high
todos add "Review acme/repo#12" --link https://github.com/acme/repo/pull/12
todos add "Send the notes" --today
todos add "Draft plan" --project billing
todos add "Explore an idea" --status someday
todos list                          # open, doing and waiting, not snoozed
todos list --status someday         # uncommitted possibilities
todos list --person "sam lee" --json   # waiting on or owed to Sam Lee, as JSON
todos list --blocked                # waiting on a blocker that is not done or dropped
todos list --all --sort closed_at --desc --per-page 20 --page 2
todos today                         # every issue picked for today
todos show 4
```

```shell
todos edit 4 --due ""               # an empty value clears a field
todos edit 4 --today                # pick it; --today=false unpicks it
todos edit 4 --status someday       # set aside, clearing pick, snooze and waiting-on
todos edit 4 --status open          # promote to unpicked work
todos edit 4 --owed-to ""           # owed to no one
todos start 4                       # doing now, which picks it; reopen sets it back to open
todos wait 4 --on QA --on 3         # waits on these people, in place of whoever it did
todos done 4 7 --reason "merged in acme/repo#12"
todos done 4 --reason shipped --comment "Released in 2.7.0"   # a comment with the change
todos drop 4                        # no longer matters
todos rm 4                          # restore brings it back; purge --yes ends it
```

Picking and snoozing clear each other. A pick stays until the issue is unpicked,
snoozed, set aside as someday, or closed. `todos today` shows a pick's day only
once it has carried over from an earlier day, so what keeps carrying over is
plain; `todos list` and `todos show` always show it.

Someday still blocks unfinished dependents, and changing it never moves related
issues. Default lists and label counts leave someday out; `--all` and an
explicit `--status` include it.

## Comments, labels, links and relations

```shell
todos comment 4 "Pinged Sam"
todos comment 4 -                   # the comment from standard input
todos edit 4 --comment "Pinged Sam" # the same, alongside any other change
todos comment edit 12 "QA on Friday" # by the comment's id; history keeps the old text
todos comment rm 12                 # restore brings it back; purge --yes removes it for good
todos label 4 review
todos unlabel 4 review
todos labels                        # with their number of open, doing and waiting issues
todos link 4 https://github.com/acme/repo/pull/12 https://linear.app/acme/issue/ABC-123
todos unlink 4 acme/repo#12         # by URL, path or ref
todos relate 7 --blocked-by 4       # or --blocks, --related, --duplicate-of
todos unrelate 7 4
```

A link is recognized by kind: a GitHub pull request or issue, a Linear issue, a
Slack thread, a file path, or any other URL. Each has a short ref, such as
`acme/repo#12` or `ABC-123`, that `unlink` and the list filters accept.

## Projects

```shell
todos project add Billing --target 2026-11-30 --description "Invoices and dunning"
todos project list
todos project edit billing --status paused
```

A new project takes the next colour in turn.

## People

Issues wait on and are owed to people, kept as records: add someone before
putting them on an issue. `--wait-on`, `--owed-to`, `--on` and `--person` take a
person's id or name, and the first three repeat.

```shell
todos person add "Sam Lee" --github samlee --slack-id U0123ABCD
todos person show "sam lee"         # with what waits on them and what is owed to them
todos person list --github samlee   # or --email, --linear-id, --slack-id
todos person edit "sam lee" --email sam@example.com --email sam@home.example
todos person edit "sam lee" --github ""   # no GitHub login
todos person edit "sam lee" --notes -     # notes from standard input; agents may read them
todos person edit 3 --private-notes "Ready for a lead role"   # never given to an agent
```

A person can have any number of emails, GitHub logins, Linear ids and Slack ids,
each naming them alone. The flags repeat, and on `person edit` they replace that
whole list; one empty value clears it. Purging a person takes them off every
issue, and an issue left waiting on no one becomes open.

## Views

Every list is a view: filters, a sort and a page, in a shape inspired by
WordPress DataViews. `list`'s flags build one; `--view` takes one whole as JSON,
inline or `-` for standard input, and `--json` prints the page with the view as
applied, ready to pass back:

```shell
echo '{"filters":[{"field":"priority","operator":"is_any","value":["urgent","high"]}],
       "sort":{"field":"due_on","direction":"asc"},"per_page":20}' | todos list --view -
```

The HTTP API and MCP take the same views.

## Output, reasons and exit codes

Every command takes `--json`, and every write takes `--reason`, a one-line
reason kept in the issue's history.

Exit codes: 0 on success, 1 when the store rejects or fails a command, 2 for a
usage error. With `--json` an error carries a code, such as `issue_not_found` or
`project_deleted`; [errors.md](errors.md) explains them.

## Where the data lives

The database is `~/.local/share/todos/todos.db`. Set `TODOS_DB` to use another
file. The log, `todos.log`, is JSON lines in the same directory;
`TODOS_LOG_LEVEL` sets its level (`debug`, `info`, `warn`, `error`; default
`info`).

With `TODOS_SERVER` set, for example to `http://127.0.0.1:8090`, every command
sends its work to that server instead of opening a database file, with the same
output and exit codes. It must be `https` unless the server is on this machine.

`make backup` copies the database to `~/Documents/backups/todos-<date>/todos.db`
(set `BACKUP_DIR` for another folder) with SQLite's online backup, so it is safe
while `todos serve` runs. Copying `todos.db` by hand is not: the file can
disagree with its `-wal` file.

## Upgrading

A new binary migrates the database when it opens it, keeping its data and id
sequence; never recreate the database. Before an upgraded binary opens it, stop
every older `todos serve`, `todos mcp` and development process that uses it,
then restart them on the new binary and reconnect MCP clients so they see the
current tools.
