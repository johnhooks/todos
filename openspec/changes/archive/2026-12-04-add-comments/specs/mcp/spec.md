## MODIFIED Requirements

### Requirement: Tools
The server SHALL offer exactly eleven tools: `list_todos`, `get_todo`, `add_todo`, `update_todo`, `add_comment`, `update_comment`, `add_link`, `remove_link`, `list_people`, `add_person` and `update_person`. Each SHALL have a description written for an agent, an input schema of type object that every call the tool accepts satisfies, and annotations marking it as touching nothing outside the list. `list_todos`, `get_todo` and `list_people` SHALL be marked read-only. The write tools SHALL be marked not read-only, `add_todo`, `add_comment`, `add_link` and `add_person` as not destructive, since they only add, and `update_todo`, `update_comment`, `remove_link` and `update_person` as destructive.

#### Scenario: Annotations
- **WHEN** the tools are listed
- **THEN** `list_todos`, `get_todo` and `list_people` have `readOnlyHint` true; `add_todo`, `add_comment`, `add_link` and `add_person` have `readOnlyHint` false and `destructiveHint` false; `update_todo`, `update_comment`, `remove_link` and `update_person` have `readOnlyHint` false and `destructiveHint` true; and every tool has `openWorldHint` false

### Requirement: Reading an issue
`get_todo` SHALL take `id`, a whole number above 0, and optional `history`, a boolean, and SHALL return the issue with its parent, sub-issues, links, comments and relations, with the same result `GET /api/issues/{id}` answers. With `history` true, the result SHALL also carry `history`, the issue's trail as Issue trail describes; without it, or with it false, the result SHALL NOT carry `history`. A missing `id`, or one that is 0, negative or not whole, SHALL be refused as invalid, naming `id`. An issue the store does not return SHALL answer the store's `issue_not_found` error.

#### Scenario: Issue with its connections
- **WHEN** `get_todo` is called for issue 4, which has parent 2, one sub-issue, a link to `acme/repo#12`, one comment, and is blocked by issue 7
- **THEN** the result carries the parent, the sub-issue, the link, the comment and a `blocked_by` relation to issue 7

#### Scenario: Unknown issue
- **WHEN** `get_todo` is called with `{"id":99}` and no issue 99 exists
- **THEN** it answers a tool error with code `issue_not_found` and the store's message

#### Scenario: Id that is not a whole number above 0
- **WHEN** `get_todo` is called with `{"id":0}` or `{"id":1.5}`
- **THEN** it answers a tool error with code `invalid` and field `id`

#### Scenario: History only when asked
- **WHEN** `get_todo` is called for issue 4 without `history`, and again with `history` true
- **THEN** the first result has no `history` key and the second carries issue 4's trail

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open, doing and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, including open, doing, waiting, someday, done and dropped issues, snoozed or not, by overriding both status and snoozed defaults; link where the item came from; give a one-line title that says what to do; set `waiting_on` to the people the next move belongs to when it belongs to someone else; give the session's repository or directory as `source`; pass the `revision` last read as `if_revision`, and on `issue_stale` read the issue again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload; never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more; and pick an item for today with `today`, or set it `doing`, only when the owner asks. They SHALL also give the people rule: `waiting_on` and `owed_to` take person ids, so find each person with `list_people` first; before adding someone, look them up with `list_people` by email or another id, and add them with `add_person` only when no one matches; add an id with `update_person` when a session learns it, giving that service's whole list with the new id in it; and when changing a person's notes or ids, pass the `revision` last read as `if_revision`, and on `person_stale` read the person again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload.

Instructions SHALL distinguish someday possibilities from committed work. Agents SHALL NOT move existing commitments to someday without the owner asking. The capture rule for commitments SHALL NOT be expanded to capture every speculative idea automatically.

The instructions SHALL also give the comment rule, kept short since they reach every session: record events with `add_comment`, or as `comment` on `update_todo` when the event changes the item; never in `notes`; `update_comment` only corrects; and `get_todo` with `history` true reads the trail. The tool descriptions SHALL carry the detail: `add_comment`'s, to put the date and source link in the body and that it leaves notes and fields alone; `update_todo`'s, to give the one-line why as `reason` and the detail as `comment`; and `update_comment`'s, to change a comment only to correct it or when the owner asks, never rewriting what the owner wrote otherwise. The capture rule's `source` SHALL apply to these writes too.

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

#### Scenario: Comment rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `add_comment`, `update_comment`, `comment`, `notes` and `history`

### Requirement: Updating an issue
`update_todo` SHALL take `id` and `if_revision`, both required, and any of `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `today`, `parent_id`, `project`, a project's name, `comment` and `source`. An omitted argument SHALL leave its field unchanged. `waiting_on` and `owed_to` SHALL take lists of person ids that replace who the issue waits on or is owed to, an empty list clearing either as null does. Null SHALL clear `notes`, `priority`, `owed_to`, `due_on` and `snoozed_until`, make the issue top level for `parent_id`, and remove it from its project for `project`. `waiting_on` SHALL take null too, though only a status other than waiting clears it, as the store requires; null for `title`, `status`, `today`, `id`, `if_revision`, `comment` or `source` SHALL be refused as invalid, naming it. `today` SHALL take `true` to pick the issue for today and `false` to unpick it. `if_revision`, a positive JSON integer no greater than 9007199254740991, SHALL be passed to the store as the revision the agent read, so an issue changed since is refused as `issue_stale` naming `if_revision`. `project` SHALL be found by name as `add_todo` finds it. `comment`, markdown text, SHALL be stored with the update as the store stores an update's comment. `source` SHALL name where the write came from, as Write entry point describes, and SHALL NOT change the issue's stored source.

The status schema and description SHALL include `someday`. Setting it aside or promoting it SHALL still require the expected revision, and SHALL NOT change dependent issues.

#### Scenario: Done from the time read
- **WHEN** `update_todo` is called for issue 4 with status `done` and the `revision` `get_todo` returned for it
- **THEN** the result is issue 4, done, with a greater `revision`

#### Scenario: Changed since it was read
- **WHEN** issue 4 is read with `get_todo`, a comment is then added to it, and `update_todo` is called with the `revision` first read
- **THEN** it answers a tool error with code `issue_stale` and field `if_revision`, and issue 4 is unchanged

#### Scenario: Change with its context
- **WHEN** `update_todo` is called for open issue 4 with status `waiting`, `waiting_on` `[7]`, reason `PR merged; waiting on QA`, comment `Merged acme/repo#12. QA runs the test plan before release.`, source `~/Projects/acme` and its read revision
- **THEN** the result is issue 4, waiting on person 7, and its newest comment has that body, entry point `mcp:~/Projects/acme`, reason `PR merged; waiting on QA` and a status change from `open` to `waiting`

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

### Requirement: Write entry point
Every write tool SHALL take an optional `reason` and SHALL record the reason when given and an entry point: `mcp:` followed by the `source` when the tool takes `source` and was given one, and `mcp` otherwise. `add_todo`, `update_todo`, `add_comment` and `update_comment` SHALL take `source`. The reason and entry point SHALL each be checked as `history` requires, so a bad one is refused as invalid, naming `reason` or `source`, before anything changes.

#### Scenario: Entry point recorded
- **WHEN** `update_todo` is called with `reason` `shipped`
- **THEN** the issue's history holds a changeset with entry point `mcp` and reason `shipped`

#### Scenario: Entry point with the session's directory
- **WHEN** `add_comment` is called with `source` `~/Projects/acme`
- **THEN** the comment's changeset has entry point `mcp:~/Projects/acme`

#### Scenario: Source on more than one line
- **WHEN** `add_comment` is called with a `source` holding a line break
- **THEN** it answers a tool error with code `invalid` and field `source`, and nothing is added

## ADDED Requirements

### Requirement: Adding a comment
`add_comment` SHALL take `id` and `body`, markdown text, both required, and optional `source` and `reason`. It SHALL add the comment to the issue as the store adds one, so it never changes the issue's fields, and it SHALL NOT take `if_revision`, since adding replaces nothing another write set; the answer carries the issue's new `revision`. Null for any argument SHALL be refused as invalid, naming it. An empty body SHALL answer the store's error naming `body`, a deleted issue `issue_deleted`, and a missing one `issue_not_found`. No MCP tool SHALL delete, restore or purge a comment.

#### Scenario: Recording an event
- **WHEN** `add_comment` is called for issue 4 with body `Dec 3: acme/repo#12 merged. https://github.com/acme/repo/pull/12`
- **THEN** the result is issue 4 with a greater `revision`, its fields unchanged, and that comment last among its comments with no attached change

#### Scenario: Two sessions at once
- **WHEN** two sessions call `add_comment` for issue 4 at the same time
- **THEN** both calls succeed and issue 4 has both comments

### Requirement: Issue trail
An issue's trail SHALL list, oldest first, one entry for each write recorded in the issue's history that created, changed, deleted or restored it, added or removed one of its links, or added or edited one of its comments that is not deleted. Writes that only touched labels or relations, and the deletion, restoration or purge of a comment, SHALL have no entry. Each entry SHALL carry `at`, the time of the write; `via`, its entry point, or an empty string when it gave none; `reason`, or an empty string; and `kind`, the first of `created`, `deleted`, `restored`, `changed`, `comment`, `comment_edited`, `link_added` and `link_removed` that applies to the write, so a write that did several of these has one entry. A `created` or `changed` entry SHALL carry `fields`, mapping each field to `[old, new]`, as history does, for each of `title`, `status`, `priority`, `due_on`, `snoozed_until`, `waiting_on` and `owed_to` that the write set or changed, with people as objects of `id` and `name`, and `name` null for a person no longer stored; and `other`, the names of the other fields it changed among `notes`, `parent_id`, `project_id` and `today_since`, without their values. A `changed` entry whose write added a comment that is not deleted SHALL carry it as `comment`, with its `id` and `body`. A `comment` entry SHALL carry `comment` the same way, with its body as it now reads. A `comment_edited` entry SHALL carry `comment`, with its `id` and its `body` as `[old, new]`. A link entry SHALL carry the link's `ref` and `url`.

#### Scenario: Trail of a followed-up item
- **WHEN** issue 4 is added through `add_todo` with source `~/Projects/acme`, gets an `add_comment`, and is set `waiting` with a reason and a comment through `update_todo`, and `get_todo` is called with `history` true
- **THEN** `history` holds three entries in that order: `created` with `via` `mcp:~/Projects/acme`, `comment` with the comment's body, and `changed` with the reason, `fields.status` from `open` to `waiting` and the update's comment

#### Scenario: People by name
- **WHEN** issue 4's `waiting_on` changed from no one to person 7, `Dana Cole`
- **THEN** that entry's `fields.waiting_on` is `[[], [{"id":7,"name":"Dana Cole"}]]`

#### Scenario: Notes edit named only
- **WHEN** the owner edits issue 4's notes
- **THEN** that entry is `changed`, with `other` `["notes"]` and no notes text

#### Scenario: Deleted comment left out
- **WHEN** a comment on issue 4 is deleted
- **THEN** the trail has no entry for that comment, its addition, its edits or its deletion

#### Scenario: Comment edit in the trail
- **WHEN** comment 12 on issue 4 is edited from `QA on Thursday` to `QA on Friday`
- **THEN** the trail holds a `comment_edited` entry for comment 12 with `body` `["QA on Thursday", "QA on Friday"]`, and comment 12's `comment` entry shows `QA on Friday`

### Requirement: Editing a comment
`update_comment` SHALL take `id`, the comment's id, `body`, markdown text, and `if_revision`, the revision of the comment's issue as last read, all required, and optional `source` and `reason`. It SHALL edit the comment as the store edits one, so a stale `if_revision` is refused as `issue_stale` naming `if_revision`, a deleted comment as `comment_deleted`, a missing one as `comment_not_found` and an empty body as the store's error naming `body`. Null for any argument SHALL be refused as invalid, naming it. It SHALL answer with the comment's issue as `get_todo` reads it.

#### Scenario: Correcting a comment
- **WHEN** `update_comment` is called for comment 12 on issue 4 with body `QA on Friday` and the `revision` last read for issue 4
- **THEN** the result is issue 4 with a greater `revision`, and comment 12 has that body and an `edited_at`

#### Scenario: Comment edit from a stale read
- **WHEN** issue 4 is read, another comment is then added to it, and `update_comment` is called for comment 12 with the `revision` first read
- **THEN** it answers a tool error with code `issue_stale` and field `if_revision`, and comment 12 is unchanged
