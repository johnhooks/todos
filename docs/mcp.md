# MCP

The MCP server makes the list a tool in agent sessions. An agent reads the list,
adds the follow-up a conversation leaves behind, links it to the pull request,
ticket or thread it came from, and marks who it waits on.

## Connecting

`todos serve` serves MCP at `/mcp`, behind the same checks as the HTTP API. It
is stateless, so a session keeps working when the server restarts. Register it
once for every project:

```shell
claude mcp add --scope user --transport http todos http://127.0.0.1:8090/mcp
```

`todos mcp` serves the same tools over standard input and output, for a client
that launches its server, so nothing needs to be running. It reaches the list as
every command does, through the database `TODOS_DB` names or the server
`TODOS_SERVER` names, and prints nothing but protocol on standard output:

```shell
claude mcp add --scope user todos -- /path/to/todos mcp
```

In a client's JSON configuration that is
`{"command": "/path/to/todos", "args": ["mcp"], "env": {"TODOS_DB": "/path/to/todos.db"}}`.
A stdio session runs the binary it launched until the client starts it again.

The server sends its own instructions, so a session needs no `CLAUDE.md` entry
to use it. They hold the capture rule, when and how an agent adds an item, and
live in `internal/mcpserver/server.go`.

## Tools

Results are the HTTP API's JSON. Every write answers with the issue as
`get_todo` reads it, or the person as `list_people` shows them.

```text
list_todos      the list, through an optional view, as --view takes one
get_todo        one issue by id, with its parent, sub-issues, links, comments and relations; history true adds its trail
add_todo        a new issue with its links and labels, project by name, people by id; waiting_on alone makes it waiting
update_todo     the fields given, null clearing one; needs if_revision; today picks or unpicks; comment explains the change; add_labels and remove_labels change labels in the same write
add_comment     a comment on an issue: an event, with its date and link; needs no if_revision
update_comment  a comment's new text, to correct it; needs the issue's if_revision
add_link        a URL or path on an issue
remove_link     a link by URL, path or ref
list_labels     every label with the number of open, doing and waiting issues carrying it
add_label       a label on an issue; needs no if_revision
remove_label    a label off an issue; needs no if_revision
list_people     people, through an optional view; find someone by email or id
add_person      a new person with any ids known and shared notes
update_person   name, ids or notes, null clearing one; ids and notes need if_revision
```

## How agents use it

The instructions ask an agent to add an item when the owner commits to a
follow-up, or when a session leaves something the owner must do later. Before
adding, it looks for an existing item by its link and changes that one instead.
It links the source, gives a one-line title that says what to do, sets the item
waiting on whoever holds the next move, and gives the session's directory as
`source`. It never closes an item unless the owner says so, or the linked work
is verifiably finished and the item asked for nothing more.

A ticket gets one item. Each hand-off to someone on it, a review requested or a
question for QA, becomes a sub-issue waiting on that person, closed when they
answer, so the ticket item keeps its own due date and waiting-on.

People are found with `list_people` by email or another id before anyone new is
added. When a session learns someone's GitHub login, Linear id or Slack id, it
adds it with `update_person`.

## Revisions

`update_todo` requires the `revision` the agent last read, as `if_revision`, so
a change made since, from any entry point, is never silently replaced. On
`issue_stale` the agent rereads the issue and re-evaluates its edit rather than
retrying it. `update_person` works the same way for ids and notes, with
`person_stale`.

## Labels

Labels are created the first time one is added, so a misspelled name makes a new
label: a session calls `list_labels` first and reuses what exists. Names equal
ignoring case, in any script, are one label (É and é, not é and e), and the
first spelling is kept. A name is one line of text with no control characters.

Adding a label an issue has, or removing one it does not carry, changes nothing;
removing a label that does not exist is refused as `label_not_found`.
`add_labels` and `remove_labels` on `update_todo` are applied in the same write
as the other fields, under its `if_revision`: a bad name changes nothing, and a
name in both lists is refused. Label changes show in the `history` trail.

## What MCP cannot do

A person's private notes never pass through MCP: no result carries them and no
tool takes them. Their `notes` are what the owner shares with agents. MCP never
deletes an issue or a comment; the command line and the HTTP API do.

Writes record the entry point `mcp`, or `mcp:<source>` when `add_todo`,
`update_todo`, `add_comment` or `update_comment` is given the session's
directory as `source`, and take an optional `reason`.

## During development

Under `make dev` a session stays connected while air rebuilds and restarts the
server, which keeps running the last good build when one fails. A tool added or
removed reaches a session once it reconnects (`/mcp`); a changed description,
schema or instructions only reaches a new conversation.
