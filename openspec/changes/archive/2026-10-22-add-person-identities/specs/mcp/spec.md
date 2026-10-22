## MODIFIED Requirements

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, snoozed or not; link where the item came from; give a one-line title that says what to do; set `waiting_on` to the people the next move belongs to when it belongs to someone else; give the session's repository or directory as `source`; pass the `updated_at` last read as `if_updated_at`, and on `issue_stale` read the issue again before retrying; and never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more. They SHALL also give the people rule: `waiting_on` and `owed_to` take person ids, so find each person with `list_people` first; before adding someone, look them up with `list_people` by email or another id, and add them with `add_person` only when no one matches; add an id with `update_person` when a session learns it, giving that service's whole list with the new id in it; and when changing a person's notes or ids, pass the `updated_at` last read as `if_updated_at`, and on `person_stale` read the person again before retrying.

#### Scenario: Instructions sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the result holds instructions naming `list_todos` and `get_todo`

#### Scenario: Capture rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `add_todo`, `source`, `if_updated_at` and `issue_stale`

#### Scenario: People rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `list_people`, `add_person`, `update_person` and `person_stale`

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
`update_person` SHALL take `id`, required, and any of `name`, `email`, `github`, `linear_id` and `slack_id`, each a list of strings replacing that service's list, `notes` and `if_updated_at`. An omitted argument SHALL leave its field unchanged, and null SHALL clear a service's identities or the notes, as an empty list clears identities; null for `id`, `name` or `if_updated_at` SHALL be refused as invalid, naming it. A call that sets or clears `notes` or any identity SHALL also give `if_updated_at`, an RFC 3339 time with an offset, or be refused as invalid naming `if_updated_at`; it SHALL be passed to the store as the person's updated timestamp the agent read, so a person changed since is refused as `person_stale` naming `if_updated_at`. A call that changes only the name MAY give it. It SHALL change the person as the store changes one, so a deleted person is refused as `person_deleted` and a missing one as `person_not_found`. It SHALL leave the person's private notes as they are.

#### Scenario: Filling in an id
- **WHEN** `update_person` is called for person 3, who has private notes and no Slack id, with `slack_id` `["u0123abcd"]` and the `updated_at` `list_people` returned for them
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
- **WHEN** `update_person` is called for person 3 with `{"github":null}` and their read time
- **THEN** person 3 has no GitHub login and keeps their other ids

#### Scenario: Null name
- **WHEN** `update_person` is called for person 3 with `{"name":null}`
- **THEN** it answers a tool error with code `invalid` and field `name`

#### Scenario: Ids without a read time
- **WHEN** `update_person` is called for person 3 with `github` `["samlee"]` but no `if_updated_at`
- **THEN** it answers a tool error with code `invalid` and field `if_updated_at`, and person 3 is unchanged
