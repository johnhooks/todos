## MODIFIED Requirements

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, including open, waiting, done and dropped issues, snoozed or not, by overriding both status and snoozed defaults; link where the item came from; give a one-line title that says what to do; set `waiting_on` to the people the next move belongs to when it belongs to someone else; give the session's repository or directory as `source`; pass the `revision` last read as `if_revision`, and on `issue_stale` read the issue again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload; never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more; and pick an item for today with `today` only when the owner asks. They SHALL also give the people rule: `waiting_on` and `owed_to` take person ids, so find each person with `list_people` first; before adding someone, look them up with `list_people` by email or another id, and add them with `add_person` only when no one matches; add an id with `update_person` when a session learns it, giving that service's whole list with the new id in it; and when changing a person's notes or ids, pass the `revision` last read as `if_revision`, and on `person_stale` read the person again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload.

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
- **THEN** the instructions name `today` and say to pick only when the owner asks

### Requirement: Updating an issue
`update_todo` SHALL take `id` and `if_revision`, both required, and any of `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `today`, `parent_id` and `project`, a project's name. An omitted argument SHALL leave its field unchanged. `waiting_on` and `owed_to` SHALL take lists of person ids that replace who the issue waits on or is owed to, an empty list clearing either as null does. Null SHALL clear `notes`, `priority`, `owed_to`, `due_on` and `snoozed_until`, make the issue top level for `parent_id`, and remove it from its project for `project`. `waiting_on` SHALL take null too, though only a status other than waiting clears it, as the store requires; null for `title`, `status`, `today`, `id` or `if_revision` SHALL be refused as invalid, naming it. `today` SHALL take `true` to pick the issue for today and `false` to unpick it. `if_revision`, a positive JSON integer no greater than 9007199254740991, SHALL be passed to the store as the revision the agent read, so an issue changed since is refused as `issue_stale` naming `if_revision`. `project` SHALL be found by name as `add_todo` finds it.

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
