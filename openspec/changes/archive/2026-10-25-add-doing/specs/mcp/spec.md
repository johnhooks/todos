## MODIFIED Requirements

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
