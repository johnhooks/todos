## MODIFIED Requirements

### Requirement: Commands
`todos` SHALL offer these commands. Issues use flat verbs: `add`, `list`, `show`, `edit`, `start`, `done`, `drop`, `reopen`, `wait`, `comment`, `label`, `unlabel`, `labels`, `relate`, `unrelate`, `link`, `unlink`, `rm`, `restore`, `purge` and `today`. Changing a comment sits under `comment`: `comment edit`, `comment rm`, `comment restore` and `comment purge`, each taking the comment's id. Projects sit under `project`: `project add`, `project list`, `project show`, `project edit`, `project rm`, `project restore` and `project purge`. People sit under `person`: `person add`, `person list`, `person show`, `person edit`, `person rm`, `person restore` and `person purge`. `serve` runs the HTTP API that `http-api` describes, the MCP server that `mcp` describes, and the pages that `web` describes. `mcp` serves the same MCP server over standard input and output, for a client that launches it. `todos --help` and `todos <command> --help` SHALL describe the commands and their flags. `todos --version` SHALL print the version.

#### Scenario: Help
- **WHEN** `todos --help` is run
- **THEN** it lists every command and exits 0

#### Scenario: Unknown command
- **WHEN** `todos finish 4` is run
- **THEN** it prints a usage error naming `finish` and exits 2

### Requirement: Showing an issue
`todos show <id>` SHALL print every field of the issue that is set, its parent, its project, its labels, its sub-issues, its links and its comments, each with its id, the time it was added, its entry point, the reason of the change it is attached to, if any, and a mark when it has been edited, and, for an issue that has been doing, when its current stretch began and its time doing in all, in hours and minutes. A deleted issue SHALL be shown marked as deleted.

#### Scenario: Show
- **WHEN** `todos show 4` is run and issue 4 has two sub-issues and a comment
- **THEN** the output includes the title, status, both sub-issues and the comment

#### Scenario: Missing issue
- **WHEN** `todos show 99` is run and there is no issue 99
- **THEN** it prints `Issue 99 does not exist.` and exits 1

#### Scenario: Time doing
- **WHEN** issue 4 was `doing` for 30 minutes yesterday, is set to `doing` again at 09:00, and `todos show 4` is run at 10:00
- **THEN** the output shows it doing since 09:00 today, and `1h 30m` doing in all

#### Scenario: Comment details
- **WHEN** `todos show 4` is run and issue 4's comment 12 was added through `mcp:~/Projects/acme` with a change whose reason is `shipped`, then edited
- **THEN** the output shows comment 12 with its id, its time, `mcp:~/Projects/acme`, `shipped` and an edited mark

### Requirement: Comments and labels
`todos comment <id> <text>` SHALL add a comment to the issue; `-` as the text SHALL read it from standard input. `todos comment edit <comment-id> <text>` SHALL replace a comment's body, with `-` reading it from standard input. `todos comment rm`, `todos comment restore` and `todos comment purge` SHALL each take one or more comment ids and delete, restore or purge each as the store does; `comment purge` SHALL refuse to run without `--yes`, as `purge` does, since it cannot be undone. `todos label <id> <name>...` SHALL add each label and `todos unlabel <id> <name>...` SHALL remove each. `todos labels` SHALL list every label with its number of open, doing and waiting issues.

#### Scenario: Labelling
- **WHEN** `todos label 4 review urgent-fix` is run
- **THEN** issue 4 carries both labels

#### Scenario: Label counts
- **WHEN** `todos labels` is run and two open issues carry `review`
- **THEN** `review` is listed with 2

#### Scenario: Editing a comment from the command line
- **WHEN** `todos comment edit 12 "QA on Friday"` is run
- **THEN** comment 12 has that body and the command prints it

#### Scenario: Deleting and restoring a comment
- **WHEN** `todos comment rm 12` is run, then `todos comment restore 12`
- **THEN** issue 4's comments leave out comment 12 after the first and include it again after the second

## ADDED Requirements

### Requirement: A comment with a change
`todos edit`, `todos start`, `todos done`, `todos drop`, `todos reopen` and `todos wait` SHALL take `--comment <text>`, with `-` reading it from standard input, and store it with each issue's change as the store stores an update's comment, attached when the change changed the issue's fields. Given more than one issue, each SHALL get the same comment. `--comment` SHALL count as something to change for `todos edit`, so `todos edit <id> --comment <text>` alone adds a free comment.

#### Scenario: Done with context
- **WHEN** `todos done 4 --reason shipped --comment "Released in 2.7.0"` is run
- **THEN** issue 4 is done and its newest comment is `Released in 2.7.0`, attached to the change with reason `shipped`

#### Scenario: Comment alone through edit
- **WHEN** `todos edit 4 --comment "Pinged Dana"` is run
- **THEN** issue 4 has that comment with no attached change, and no usage error is printed
