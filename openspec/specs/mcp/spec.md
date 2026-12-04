# mcp Specification

## Purpose
The MCP server `todos serve` provides at `/mcp`, so any Claude session connected to it can read and change the list through the same service and rules as the command line and the HTTP API: its transport and protection, tools, arguments, writes, results, errors, instructions and log.

## Requirements

### Requirement: Serving MCP
`todos serve` SHALL serve MCP at `/mcp`, on the same address as the HTTP API, over the Streamable HTTP transport. Each POST SHALL be answered on its own, with no session: the server SHALL NOT issue an `Mcp-Session-Id`, and a tool call SHALL be answered without an earlier `initialize` on the same connection, so a client keeps working across a server restart. A GET or DELETE on `/mcp` SHALL answer status 405. The server SHALL advertise the tools capability alone, without list changes or logging, since it sends no notifications, so a client has no reason to hold a request open to listen for them. A request to `/mcp` SHALL pass the HTTP API's local request protection, its 1 MiB body limit and its request log before MCP reads it.

#### Scenario: Tool list
- **WHEN** a client initializes and lists the tools at `/mcp`
- **THEN** the server answers with exactly the tools `Tools` names, and no `Mcp-Session-Id` header

#### Scenario: Nothing to listen for
- **WHEN** a client initializes at `/mcp`
- **THEN** the capabilities hold `tools` with no `listChanged`, and no `logging`

#### Scenario: Call without a session
- **WHEN** a `tools/call` for `get_todo` is sent to `/mcp` with no earlier `initialize`
- **THEN** it is answered with the issue

#### Scenario: Behind the server's protection
- **WHEN** a POST to `/mcp` carries `Host: untrusted.example`, or `Sec-Fetch-Site: cross-site`
- **THEN** it is rejected with status 403 and code `forbidden` before any tool runs

### Requirement: Tools
The server SHALL offer exactly nine tools: `list_todos`, `get_todo`, `add_todo`, `update_todo`, `add_link`, `remove_link`, `list_people`, `add_person` and `update_person`. Each SHALL have a description written for an agent, an input schema of type object that every call the tool accepts satisfies, and annotations marking it as touching nothing outside the list. `list_todos`, `get_todo` and `list_people` SHALL be marked read-only. The write tools SHALL be marked not read-only, `add_todo`, `add_link` and `add_person` as not destructive, since they only add, and `update_todo`, `remove_link` and `update_person` as destructive.

#### Scenario: Annotations
- **WHEN** the tools are listed
- **THEN** `list_todos`, `get_todo` and `list_people` have `readOnlyHint` true; `add_todo`, `add_link` and `add_person` have `readOnlyHint` false and `destructiveHint` false; `update_todo`, `remove_link` and `update_person` have `readOnlyHint` false and `destructiveHint` true; and every tool has `openWorldHint` false

### Requirement: Tool arguments
A tool's arguments SHALL be a JSON object holding only the keys its input schema names, each at most once, each with a value of the JSON type the schema gives. A key the tool does not take, a key given twice, a value of the wrong JSON type, and arguments that are not an object SHALL be refused as a tool error with code `invalid`, naming the key, before the store is called. Absent arguments SHALL count as an empty object.

#### Scenario: Unknown argument
- **WHEN** `list_todos` is called with `{"status":"open"}`
- **THEN** it answers a tool error with code `invalid` and field `status`

#### Scenario: Repeated argument
- **WHEN** `get_todo` is called with `{"id":1,"id":2}`
- **THEN** it answers a tool error with code `invalid` and field `id`

#### Scenario: Argument of the wrong type
- **WHEN** `get_todo` is called with `{"id":"4"}`
- **THEN** it answers a tool error with code `invalid` and field `id`

### Requirement: Listing issues
`list_todos` SHALL take an optional `view`, a JSON object read exactly as `list-query` reads a view, so its keys, filters, sorting, paging and limits behave as they do for `--view` and the HTTP API. It SHALL return the issues the view selects with the same result `GET /api/issues` answers for that view: `items`, `total`, `page`, `per_page`, `total_pages` and the view as applied. Without a view it SHALL return the list's defaults. A `view` that is not an object, such as a string holding JSON, SHALL be refused as invalid, naming `view`. Its description SHALL name each field a view can filter issues on, with the operators each accepts, and each field it names SHALL be accepted in a filter.

#### Scenario: Default list
- **WHEN** `list_todos` is called with no arguments
- **THEN** it returns the open, doing and waiting issues that are neither snoozed nor deleted, and the view as applied holds those defaults as filters

#### Scenario: Two filters
- **WHEN** `list_todos` is called with a view holding filters `status` `is` `waiting` and `person` `is` 3
- **THEN** only waiting issues that wait on or are owed to person 3 are returned

#### Scenario: Error about a filter
- **WHEN** `list_todos` is called with a view whose second filter is `priority` `is` `critical`
- **THEN** it answers a tool error with code `invalid`, field `filters[1]`, and `filter` holding index 1 and the detail alone

#### Scenario: View as a string
- **WHEN** `list_todos` is called with `{"view":"{\"per_page\":1}"}`
- **THEN** it answers a tool error with code `invalid` and field `view`

#### Scenario: Fields named in the description
- **WHEN** `list_todos` is called with a filter on each field its description names
- **THEN** none is refused for its field

#### Scenario: Today's list
- **WHEN** `list_todos` is called with a view holding the filter `today` `is` true
- **THEN** it returns the issues picked for today

### Requirement: Reading an issue
`get_todo` SHALL take `id`, a whole number above 0, and SHALL return the issue with its parent, sub-issues, links, comments and relations, with the same result `GET /api/issues/{id}` answers. A missing `id`, or one that is 0, negative or not whole, SHALL be refused as invalid, naming `id`. An issue the store does not return SHALL answer the store's `issue_not_found` error.

#### Scenario: Issue with its connections
- **WHEN** `get_todo` is called for issue 4, which has parent 2, one sub-issue, a link to `acme/repo#12`, one comment, and is blocked by issue 7
- **THEN** the result carries the parent, the sub-issue, the link, the comment and a `blocked_by` relation to issue 7

#### Scenario: Unknown issue
- **WHEN** `get_todo` is called with `{"id":99}` and no issue 99 exists
- **THEN** it answers a tool error with code `issue_not_found` and the store's message

#### Scenario: Id that is not a whole number above 0
- **WHEN** `get_todo` is called with `{"id":0}` or `{"id":1.5}`
- **THEN** it answers a tool error with code `invalid` and field `id`

### Requirement: Tool results
A tool's result SHALL be JSON in the HTTP API's names and forms, as its `Responses` requirement describes, given twice: as structured content, and as one text block holding the same JSON, for clients that read only text. A person SHALL leave out `private_notes`, which stay the owner's: no result carries them, and no tool takes them.

#### Scenario: Same answer as the HTTP API
- **WHEN** `get_todo` is called for issue 4, and `GET /api/issues/4` is requested
- **THEN** the tool's structured content, its text parsed as JSON, and the API's body are equal

#### Scenario: A person without private notes
- **WHEN** person 3 has notes and private notes and `list_people` lists them, and `GET /api/people` is requested
- **THEN** the tool's item for person 3 carries the notes and no `private_notes` key, and equals the API's item with `private_notes` taken out

### Requirement: Tool errors
A refused or failed call SHALL answer a tool result marked as an error, not a protocol error, whose structured content and text hold the HTTP API's error shape: `{"error":{"code":...,"message":...}}` with `field` and `filter` as that shape gives them. An internal error's message SHALL NOT include its cause; the cause SHALL be logged with the tool's name.

#### Scenario: Internal failure
- **WHEN** `list_todos` fails because the database cannot be read
- **THEN** it answers a tool error with code `internal`, its message does not contain the error's text, and the log holds the cause and `list_todos`

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open, doing and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, including open, doing, waiting, someday, done and dropped issues, snoozed or not, by overriding both status and snoozed defaults; link where the item came from; give a one-line title that says what to do; set `waiting_on` to the people the next move belongs to when it belongs to someone else; give the session's repository or directory as `source`; pass the `revision` last read as `if_revision`, and on `issue_stale` read the issue again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload; never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more; and pick an item for today with `today`, or set it `doing`, only when the owner asks. They SHALL also give the people rule: `waiting_on` and `owed_to` take person ids, so find each person with `list_people` first; before adding someone, look them up with `list_people` by email or another id, and add them with `add_person` only when no one matches; add an id with `update_person` when a session learns it, giving that service's whole list with the new id in it; and when changing a person's notes or ids, pass the `revision` last read as `if_revision`, and on `person_stale` read the person again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload.

Instructions SHALL distinguish someday possibilities from committed work. Agents SHALL NOT move existing commitments to someday without the owner asking. The capture rule for commitments SHALL NOT be expanded to capture every speculative idea automatically.

#### Scenario: Instructions sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the result holds instructions naming `list_todos` and `get_todo`

#### Scenario: Capture rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `add_todo`, `source`, `if_revision` and `issue_stale`

#### Scenario: People rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `list_people`, `add_person`, `update_person` and `person_stale`

#### Scenario: Pick rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `today` and `doing`, and say to pick an item or set it doing only when the owner asks

#### Scenario: Someday in duplicate searches
- **WHEN** a client initializes
- **THEN** the instructions include someday in the all-status search used before capturing linked work

### Requirement: Tool log
Each tool call SHALL be logged once when it finishes, in the log beside the database, with the tool's name, its outcome, `ok` or the error code, and its duration. The log SHALL NOT hold a call's arguments or its result.

#### Scenario: Logged call
- **WHEN** `list_todos` is called with a view searching for `Launch`
- **THEN** the log holds one entry for tool `list_todos` with outcome `ok`, and no entry contains `Launch`

### Requirement: Adding an issue
`add_todo` SHALL take `title`, required, and optionally `notes`, `status`, `priority`, `waiting_on` and `owed_to`, each a list of person ids, `due_on`, `snoozed_until`, `source`, `parent_id`, `project`, a project's name, `links`, a list of URLs or paths, and `today`, a boolean that picks the issue for today. It SHALL add the issue and its links in one write, as the store adds one, so the store's rules and messages apply unchanged. Without `project`, the issue SHALL take its parent's project, as the store does. A `project` the store does not find by name SHALL be refused as `project_not_found`, naming `project`, and one that is deleted as `project_deleted`, naming `project`; in both cases nothing SHALL be added, and a write tool SHALL never create a project. Null for any argument SHALL be refused as invalid, naming it.

The status schema and description SHALL include `someday` as possible work that is not currently committed. Store Someday rules SHALL apply.

#### Scenario: Capture with a link
- **WHEN** `add_todo` is called with title `Reply on ABC-123`, source `acme/repo` and links `["https://linear.app/acme/issue/ABC-123"]`
- **THEN** the result is an open issue with source `acme/repo` and one link of kind `linear_issue` and ref `ABC-123`

#### Scenario: Unknown project
- **WHEN** `add_todo` is called with project `Nowhere` and no project has that name
- **THEN** it answers a tool error with code `project_not_found` and field `project`, and no issue is added

#### Scenario: Deleted project
- **WHEN** `add_todo` is called with project `Gone`, a deleted project
- **THEN** it answers a tool error with code `project_deleted` and field `project`

#### Scenario: Waiting on a person by id
- **WHEN** `add_todo` is called with title `Review acme/repo#12`, status `waiting` and `waiting_on` `[3]`, and person 3 is `Sam Lee`
- **THEN** the result is a waiting issue whose `waiting_on` is `[{"id":3,"name":"Sam Lee"}]`

#### Scenario: Added for today
- **WHEN** `add_todo` is called with title `Reply on ABC-123` and `today` true on 2026-10-23
- **THEN** the result is an open issue whose `today_since` is `2026-10-23`

### Requirement: Updating an issue
`update_todo` SHALL take `id` and `if_revision`, both required, and any of `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `today`, `parent_id` and `project`, a project's name. An omitted argument SHALL leave its field unchanged. `waiting_on` and `owed_to` SHALL take lists of person ids that replace who the issue waits on or is owed to, an empty list clearing either as null does. Null SHALL clear `notes`, `priority`, `owed_to`, `due_on` and `snoozed_until`, make the issue top level for `parent_id`, and remove it from its project for `project`. `waiting_on` SHALL take null too, though only a status other than waiting clears it, as the store requires; null for `title`, `status`, `today`, `id` or `if_revision` SHALL be refused as invalid, naming it. `today` SHALL take `true` to pick the issue for today and `false` to unpick it. `if_revision`, a positive JSON integer no greater than 9007199254740991, SHALL be passed to the store as the revision the agent read, so an issue changed since is refused as `issue_stale` naming `if_revision`. `project` SHALL be found by name as `add_todo` finds it.

The status schema and description SHALL include `someday`. Setting it aside or promoting it SHALL still require the expected revision, and SHALL NOT change dependent issues.

#### Scenario: Done from the time read
- **WHEN** `update_todo` is called for issue 4 with status `done` and the `revision` `get_todo` returned for it
- **THEN** the result is issue 4, done, with a greater `revision`

#### Scenario: Changed since it was read
- **WHEN** issue 4 is read with `get_todo`, a comment is then added to it, and `update_todo` is called with the `revision` first read
- **THEN** it answers a tool error with code `issue_stale` and field `if_revision`, and issue 4 is unchanged

#### Scenario: Read time missing
- **WHEN** `update_todo` is called with `id` and `status` but no `if_revision`
- **THEN** it answers a tool error with code `invalid` and field `if_revision`

#### Scenario: Clearing with null
- **WHEN** `update_todo` is called for an issue owed to person 3 in a project, with high priority, with `{"owed_to":null,"project":null,"priority":null}` and its read revision
- **THEN** the issue is owed to no one, is in no project, has priority none, and its other fields are unchanged

#### Scenario: Picked from the time read
- **WHEN** `update_todo` is called for issue 4 with `today` true and its read revision, on 2026-10-23
- **THEN** the result is issue 4, picked on `2026-10-23`

#### Scenario: Invalid or legacy precondition
- **WHEN** the tool receives a non-integer, null, nonpositive or out-of-range `if_revision`, or the legacy `if_updated_at` argument
- **THEN** it refuses the call as `invalid`, naming the invalid argument, without writing

### Requirement: Links
`add_link` SHALL take `id` and `url`, a URL or path, and add the link as the store adds one. `remove_link` SHALL take `id` and `link`, a URL, path or ref, and remove the link it matches as the store does. Neither SHALL take `if_revision`, since neither replaces what another write set.

#### Scenario: Adding a link
- **WHEN** `add_link` is called for issue 4 with `https://github.com/Acme/Repo/pull/12`
- **THEN** the result's links include one of kind `github_pr` and ref `acme/repo#12`

#### Scenario: Removing a link by its ref
- **WHEN** `remove_link` is called for issue 4 with `acme/repo#12`
- **THEN** the result's links no longer include it

### Requirement: Write results
Every write tool on an issue SHALL answer with the issue it added or changed, read after the write with the same result `get_todo` gives, so the answer carries the issue's links and its current `revision`. `add_person` and `update_person` SHALL answer with the person, read after the write, as `list_people` shows them, so the answer carries their current `revision`.

#### Scenario: Chained writes
- **WHEN** `add_link` is called for issue 4, then `update_todo` is called for it with the `revision` from `add_link`'s result
- **THEN** the update applies

### Requirement: Write entry point
Every write tool SHALL take an optional `reason` and SHALL record entry point `mcp`, and the reason when given, each checked as `history` requires, so a bad reason is refused as invalid, naming `reason`, before anything changes.

#### Scenario: Entry point recorded
- **WHEN** `update_todo` is called with `reason` `shipped`
- **THEN** the issue's history holds a changeset with entry point `mcp` and reason `shipped`

### Requirement: Listing people
`list_people` SHALL take an optional `view`, read as `list-query` reads a view for people, so its filters, search, sorting, paging and limits behave as they do for `todos person list --view` and `GET /api/people`. It SHALL return the people the view selects in the HTTP API's page form, each without `private_notes`. Without a view it SHALL return live people by name. Its description SHALL name each field a view can filter people on, with the operators each accepts, and each field it names SHALL be accepted in a filter.

#### Scenario: Everyone
- **WHEN** `list_people` is called with no arguments, and `Alex Kim`, `Sam Lee` and deleted `Jo Park` exist
- **THEN** it returns `Alex Kim` and `Sam Lee`, in that order, with no `private_notes` key on either

#### Scenario: Someone by email
- **WHEN** `list_people` is called with a view holding the filter `email` `is` `SAM@example.com` and `Sam Lee` has `sam@example.com`
- **THEN** only `Sam Lee` is returned

#### Scenario: Fields named in the description
- **WHEN** `list_people` is called with a filter on each field its description names
- **THEN** none is refused for its field

### Requirement: Adding a person
`add_person` SHALL take `name`, required, and optionally `email`, `github`, `linear_id` and `slack_id`, each a list of strings, and `notes`, and add the person as the store adds one, so the store's rules, codes and messages apply unchanged. Null for any argument SHALL be refused as invalid, naming it.

#### Scenario: Seeding from a roster
- **WHEN** `add_person` is called with name `Sam Lee`, email `["sam@example.com"]` and notes `Owns the billing service`
- **THEN** the result is the person, with that email and those notes and no `private_notes` key

#### Scenario: Email already held
- **WHEN** `add_person` is called with name `Alex Kim` and email `["SAM@example.com"]`, and `Sam Lee` has `sam@example.com`
- **THEN** it answers a tool error with code `person_exists` and field `email`, and no person is added

#### Scenario: Private notes not taken
- **WHEN** `add_person` is called with name `Sam Lee` and private notes `Ready for a lead role`
- **THEN** it answers a tool error with code `invalid` and field `private_notes`, and no person is added

### Requirement: Updating a person
`update_person` SHALL take `id`, required, and any of `name`, `email`, `github`, `linear_id` and `slack_id`, each a list of strings replacing that service's list, `notes` and `if_revision`. An omitted argument SHALL leave its field unchanged, and null SHALL clear a service's identities or the notes, as an empty list clears identities; null for `id`, `name` or `if_revision` SHALL be refused as invalid, naming it. A call that sets or clears `notes` or any identity SHALL also give `if_revision`, a positive JSON integer no greater than 9007199254740991, or be refused as invalid naming `if_revision`; it SHALL be passed to the store as the person's revision the agent read, so a person changed since is refused as `person_stale` naming `if_revision`. A call that changes only the name MAY give it. It SHALL change the person as the store changes one, so a deleted person is refused as `person_deleted` and a missing one as `person_not_found`. It SHALL leave the person's private notes as they are.

#### Scenario: Filling in an id
- **WHEN** `update_person` is called for person 3, who has private notes and no Slack id, with `slack_id` `["u0123abcd"]` and the `revision` `list_people` returned for them
- **THEN** the result has the Slack id `U0123ABCD`, a greater revision and every other business field unchanged, and person 3 keeps their private notes

#### Scenario: Notes from the version read
- **WHEN** `update_person` is called for person 3 with notes `Prefers calls` and the `revision` `list_people` returned for them
- **THEN** the result has those notes and a greater `revision`

#### Scenario: Notes changed since they were read
- **WHEN** person 3 is listed, the owner then edits their notes, and `update_person` is called with new notes and the `revision` first read
- **THEN** it answers a tool error with code `person_stale` and field `if_revision`, and the owner's notes stay

#### Scenario: Notes without a read time
- **WHEN** `update_person` is called for person 3 with notes but no `if_revision`
- **THEN** it answers a tool error with code `invalid` and field `if_revision`

#### Scenario: Clearing an identity
- **WHEN** `update_person` is called for person 3 with `{"github":null}` and their read revision
- **THEN** person 3 has no GitHub login and keeps their other ids

#### Scenario: Null name
- **WHEN** `update_person` is called for person 3 with `{"name":null}`
- **THEN** it answers a tool error with code `invalid` and field `name`

#### Scenario: Ids without a read time
- **WHEN** `update_person` is called for person 3 with `github` `["samlee"]` but no `if_revision`
- **THEN** it answers a tool error with code `invalid` and field `if_revision`, and person 3 is unchanged

#### Scenario: Invalid or legacy precondition
- **WHEN** the tool receives a non-integer, null, nonpositive or out-of-range `if_revision`, or the legacy `if_updated_at` argument
- **THEN** it refuses the call as `invalid`, naming the invalid argument, without writing

### Requirement: Serving MCP over stdio
`todos mcp` SHALL serve MCP over its standard input and output, one JSON-RPC message per line, with the tools, instructions and capabilities served at `/mcp`. A process SHALL hold one session, which the client starts with `initialize`, and SHALL exit 0 when its standard input closes or it is interrupted. It SHALL reach the list as every other command does: the database `TODOS_DB` names, or the server `TODOS_SERVER` names. Its standard output SHALL carry nothing but protocol messages. Its writes SHALL record entry point `mcp`, with a reason only when the tool call gives one; the command's own `--reason` SHALL NOT be recorded.

#### Scenario: Tools over stdio
- **WHEN** `todos mcp` reads an `initialize` and a `tools/list` on its standard input, and the input closes once both are answered
- **THEN** it answers both on standard output, with the instructions and exactly the tools `Tools` names, every line it writes is a JSON-RPC message, and it exits 0

#### Scenario: Write over stdio
- **WHEN** `add_todo` is called through `todos mcp`, on a local database or with `TODOS_SERVER` naming a running server
- **THEN** that list holds the issue, recorded with entry point `mcp`

#### Scenario: Command's reason not recorded
- **WHEN** `todos mcp --reason batch` is run and `add_todo` is called through it with no `reason`
- **THEN** the issue's changeset has entry point `mcp` and no reason

#### Scenario: Stopped by an interrupt
- **WHEN** `todos mcp` is interrupted while its standard input is still open
- **THEN** it exits 0
