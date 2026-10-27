## MODIFIED Requirements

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
