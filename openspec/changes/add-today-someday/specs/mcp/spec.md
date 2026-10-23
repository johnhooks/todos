## MODIFIED Requirements

### Requirement: Listing issues
`list_todos` SHALL take an optional `view`, a JSON object read exactly as `list-query` reads a view, so its keys, filters, sorting, paging and limits behave as they do for `--view` and the HTTP API. It SHALL return the issues the view selects with the same result `GET /api/issues` answers for that view: `items`, `total`, `page`, `per_page`, `total_pages` and the view as applied. Without a view it SHALL return the list's defaults. A `view` that is not an object, such as a string holding JSON, SHALL be refused as invalid, naming `view`. Its description SHALL name each field a view can filter issues on, with the operators each accepts, and each field it names SHALL be accepted in a filter.

#### Scenario: Default list
- **WHEN** `list_todos` is called with no arguments
- **THEN** it returns the open and waiting issues that are not snoozed, set aside for Someday or deleted, and the view as applied holds those defaults as filters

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
- **THEN** it returns the issues in Today: picked, due on or before today, or snoozed until today

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, snoozed or not; link where the item came from; give a one-line title that says what to do; set `waiting_on` to the people the next move belongs to when it belongs to someone else; give the session's repository or directory as `source`; pass the `updated_at` last read as `if_updated_at`, and on `issue_stale` read the issue again before retrying; never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more; and pick an item for today with `today`, or set it aside with `someday`, only when the owner asks. They SHALL also give the people rule: `waiting_on` and `owed_to` take person ids, so find each person with `list_people` first; before adding someone, look them up with `list_people` by email or another id, and add them with `add_person` only when no one matches; add an id with `update_person` when a session learns it, giving that service's whole list with the new id in it; and when changing a person's notes or ids, pass the `updated_at` last read as `if_updated_at`, and on `person_stale` read the person again before retrying.

#### Scenario: Instructions sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the result holds instructions naming `list_todos` and `get_todo`

#### Scenario: Capture rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `add_todo`, `source`, `if_updated_at` and `issue_stale`

#### Scenario: People rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `list_people`, `add_person`, `update_person` and `person_stale`

#### Scenario: Pick rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `today` and `someday`

### Requirement: Adding an issue
`add_todo` SHALL take `title`, required, and optionally `notes`, `status`, `priority`, `waiting_on` and `owed_to`, each a list of person ids, `due_on`, `snoozed_until`, `source`, `parent_id`, `project`, a project's name, `links`, a list of URLs or paths, and `today` and `someday`, booleans that pick the issue for today or set it aside for Someday. It SHALL add the issue and its links in one write, as the store adds one, so the store's rules and messages apply unchanged. Without `project`, the issue SHALL take its parent's project, as the store does. A `project` the store does not find by name SHALL be refused as `project_not_found`, naming `project`, and one that is deleted as `project_deleted`, naming `project`; in both cases nothing SHALL be added, and a write tool SHALL never create a project. Null for any argument SHALL be refused as invalid, naming it.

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
`update_todo` SHALL take `id` and `if_updated_at`, both required, and any of `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `today`, `someday`, `parent_id` and `project`, a project's name. An omitted argument SHALL leave its field unchanged. `waiting_on` and `owed_to` SHALL take lists of person ids that replace who the issue waits on or is owed to, an empty list clearing either as null does. Null SHALL clear `notes`, `priority`, `owed_to`, `due_on` and `snoozed_until`, make the issue top level for `parent_id`, and remove it from its project for `project`. `waiting_on` SHALL take null too, though only a status other than waiting clears it, as the store requires; null for `title`, `status`, `today`, `someday`, `id` or `if_updated_at` SHALL be refused as invalid, naming it. `today` and `someday` SHALL take `true` to pick the issue for today or set it aside for Someday, and `false` to take it out. `if_updated_at`, an RFC 3339 time with an offset, SHALL be passed to the store as the updated timestamp the agent read, so an issue changed since is refused as `issue_stale` naming `if_updated_at`. `project` SHALL be found by name as `add_todo` finds it.

#### Scenario: Done from the time read
- **WHEN** `update_todo` is called for issue 4 with status `done` and the `updated_at` `get_todo` returned for it
- **THEN** the result is issue 4, done, with a later `updated_at`

#### Scenario: Changed since it was read
- **WHEN** issue 4 is read with `get_todo`, a comment is then added to it, and `update_todo` is called with the `updated_at` first read
- **THEN** it answers a tool error with code `issue_stale` and field `if_updated_at`, and issue 4 is unchanged

#### Scenario: Read time missing
- **WHEN** `update_todo` is called with `id` and `status` but no `if_updated_at`
- **THEN** it answers a tool error with code `invalid` and field `if_updated_at`

#### Scenario: Clearing with null
- **WHEN** `update_todo` is called for an issue owed to person 3 in a project, with high priority, with `{"owed_to":null,"project":null,"priority":null}` and its read time
- **THEN** the issue is owed to no one, is in no project, has priority none, and its other fields are unchanged

#### Scenario: Set aside from the time read
- **WHEN** `update_todo` is called for picked issue 4 with `someday` true and its read time
- **THEN** the result is issue 4, set aside for Someday and no longer picked
