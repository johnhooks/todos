## MODIFIED Requirements

### Requirement: Tools
The server SHALL offer exactly nine tools: `list_todos`, `get_todo`, `add_todo`, `update_todo`, `add_link`, `remove_link`, `list_people`, `add_person` and `update_person`. Each SHALL have a description written for an agent, an input schema of type object that every call the tool accepts satisfies, and annotations marking it as touching nothing outside the list. `list_todos`, `get_todo` and `list_people` SHALL be marked read-only. The write tools SHALL be marked not read-only, `add_todo`, `add_link` and `add_person` as not destructive, since they only add, and `update_todo`, `remove_link` and `update_person` as destructive.

#### Scenario: Annotations
- **WHEN** the tools are listed
- **THEN** `list_todos`, `get_todo` and `list_people` have `readOnlyHint` true; `add_todo`, `add_link` and `add_person` have `readOnlyHint` false and `destructiveHint` false; `update_todo`, `remove_link` and `update_person` have `readOnlyHint` false and `destructiveHint` true; and every tool has `openWorldHint` false

### Requirement: Tool results
A tool's result SHALL be JSON in the HTTP API's names and forms, as its `Responses` requirement describes, given twice: as structured content, and as one text block holding the same JSON, for clients that read only text. A person SHALL leave out `private_notes`, which stay the owner's: no result carries them, and no tool takes them.

#### Scenario: Same answer as the HTTP API
- **WHEN** `get_todo` is called for issue 4, and `GET /api/issues/4` is requested
- **THEN** the tool's structured content, its text parsed as JSON, and the API's body are equal

#### Scenario: A person without private notes
- **WHEN** person 3 has notes and private notes and `list_people` lists them, and `GET /api/people` is requested
- **THEN** the tool's item for person 3 carries the notes and no `private_notes` key, and equals the API's item with `private_notes` taken out

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, snoozed or not; link where the item came from; give a one-line title that says what to do; set `waiting_on` when the next move belongs to someone else; give the session's repository or directory as `source`; pass the `updated_at` last read as `if_updated_at`, and on `issue_stale` read the issue again before retrying; and never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more. They SHALL also give the people rule: before adding someone, look them up with `list_people` by email or another id, and add them with `add_person` only when no one matches; fill in an id with `update_person` when a session learns it; and when changing a person's notes, pass the `updated_at` last read as `if_updated_at`, and on `person_stale` read the person again before retrying.

#### Scenario: Instructions sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the result holds instructions naming `list_todos` and `get_todo`

#### Scenario: Capture rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `add_todo`, `source`, `if_updated_at` and `issue_stale`

#### Scenario: People rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `list_people`, `add_person`, `update_person` and `person_stale`

### Requirement: Write results
Every write tool on an issue SHALL answer with the issue it added or changed, read after the write with the same result `get_todo` gives, so the answer carries the issue's links and its new `updated_at`. `add_person` and `update_person` SHALL answer with the person, read after the write, as `list_people` shows them, so the answer carries their new `updated_at`.

#### Scenario: Chained writes
- **WHEN** `add_link` is called for issue 4, then `update_todo` is called for it with the `updated_at` from `add_link`'s result
- **THEN** the update applies

## ADDED Requirements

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
`add_person` SHALL take `name`, required, and optionally `email`, `github`, `linear_id`, `slack_id` and `notes`, and add the person as the store adds one, so the store's rules, codes and messages apply unchanged. Null for any argument SHALL be refused as invalid, naming it.

#### Scenario: Seeding from a roster
- **WHEN** `add_person` is called with name `Sam Lee`, email `sam@example.com` and notes `Owns the billing service`
- **THEN** the result is the person, with that email and those notes and no `private_notes` key

#### Scenario: Email already held
- **WHEN** `add_person` is called with name `Alex Kim` and email `SAM@example.com`, and `Sam Lee` has `sam@example.com`
- **THEN** it answers a tool error with code `person_exists` and field `email`, and no person is added

#### Scenario: Private notes not taken
- **WHEN** `add_person` is called with name `Sam Lee` and private notes `Ready for a lead role`
- **THEN** it answers a tool error with code `invalid` and field `private_notes`, and no person is added

### Requirement: Updating a person
`update_person` SHALL take `id`, required, and any of `name`, `email`, `github`, `linear_id`, `slack_id`, `notes` and `if_updated_at`. An omitted argument SHALL leave its field unchanged, and null SHALL clear an identity or the notes; null for `id`, `name` or `if_updated_at` SHALL be refused as invalid, naming it. A call that sets `notes`, or clears them, SHALL also give `if_updated_at`, an RFC 3339 time with an offset, or be refused as invalid naming `if_updated_at`; it SHALL be passed to the store as the person's updated timestamp the agent read, so a person changed since is refused as `person_stale` naming `if_updated_at`. A call that changes only the name or identities MAY give it. It SHALL change the person as the store changes one, so a deleted person is refused as `person_deleted` and a missing one as `person_not_found`. It SHALL leave the person's private notes as they are.

#### Scenario: Filling in an id
- **WHEN** `update_person` is called for person 3, who has private notes, with `slack_id` `u0123abcd` and no read time
- **THEN** the result has the Slack id `U0123ABCD` and every other field unchanged, and person 3 keeps their private notes

#### Scenario: Notes from the version read
- **WHEN** `update_person` is called for person 3 with notes `Prefers calls` and the `updated_at` `list_people` returned for them
- **THEN** the result has those notes and a later `updated_at`

#### Scenario: Notes changed since they were read
- **WHEN** person 3 is listed, the owner then edits their notes, and `update_person` is called with new notes and the `updated_at` first read
- **THEN** it answers a tool error with code `person_stale` and field `if_updated_at`, and the owner's notes stay

#### Scenario: Notes without a read time
- **WHEN** `update_person` is called for person 3 with notes but no `if_updated_at`
- **THEN** it answers a tool error with code `invalid` and field `if_updated_at`

#### Scenario: Clearing an identity
- **WHEN** `update_person` is called for person 3 with `{"github":null}`
- **THEN** person 3 has no GitHub login and keeps their other ids

#### Scenario: Null name
- **WHEN** `update_person` is called for person 3 with `{"name":null}`
- **THEN** it answers a tool error with code `invalid` and field `name`
