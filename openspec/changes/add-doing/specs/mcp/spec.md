## MODIFIED Requirements

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open, doing and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, including open, doing, waiting, done and dropped issues, snoozed or not, by overriding both status and snoozed defaults; link where the item came from; give a one-line title that says what to do; set `waiting_on` to the people the next move belongs to when it belongs to someone else; give the session's repository or directory as `source`; pass the `revision` last read as `if_revision`, and on `issue_stale` read the issue again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload; never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more; and pick an item for today with `today`, or set it `doing`, only when the owner asks. They SHALL also give the people rule: `waiting_on` and `owed_to` take person ids, so find each person with `list_people` first; before adding someone, look them up with `list_people` by email or another id, and add them with `add_person` only when no one matches; add an id with `update_person` when a session learns it, giving that service's whole list with the new id in it; and when changing a person's notes or ids, pass the `revision` last read as `if_revision`, and on `person_stale` read the person again and re-evaluate the intended edit before retrying; never merely replace the precondition on an unchanged stale payload.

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
