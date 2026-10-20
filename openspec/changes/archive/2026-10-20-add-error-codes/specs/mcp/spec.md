## MODIFIED Requirements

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

### Requirement: Instructions
The server SHALL send instructions when a client initializes, saying that the list holds the owner's follow-ups, that `list_todos` takes a view and starts from open and waiting issues, and that `get_todo` returns an issue with everything connected to it. The instructions SHALL also give the capture rule: add an item when the owner commits to a follow-up, or when a session leaves something the owner must do later; look first for an existing item by its link, snoozed or not; link where the item came from; give a one-line title that says what to do; set `waiting_on` when the next move belongs to someone else; give the session's repository or directory as `source`; pass the `updated_at` last read as `if_updated_at`, and on `issue_stale` read the issue again before retrying; and never close an item unless the owner says so, or its linked work is verifiably finished and the item asked for nothing more.

#### Scenario: Instructions sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the result holds instructions naming `list_todos` and `get_todo`

#### Scenario: Capture rule sent
- **WHEN** a client initializes at `/mcp`
- **THEN** the instructions name `add_todo`, `source`, `if_updated_at` and `issue_stale`

### Requirement: Adding an issue
`add_todo` SHALL take `title`, required, and optionally `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `source`, `parent_id`, `project`, a project's name, and `links`, a list of URLs or paths. It SHALL add the issue and its links in one write, as the store adds one, so the store's rules and messages apply unchanged. Without `project`, the issue SHALL take its parent's project, as the store does. A `project` the store does not find by name SHALL be refused as `project_not_found`, naming `project`, and one that is deleted as `project_deleted`, naming `project`; in both cases nothing SHALL be added, and a write tool SHALL never create a project. Null for any argument SHALL be refused as invalid, naming it.

#### Scenario: Capture with a link
- **WHEN** `add_todo` is called with title `Reply on ABC-123`, source `acme/repo` and links `["https://linear.app/acme/issue/ABC-123"]`
- **THEN** the result is an open issue with source `acme/repo` and one link of kind `linear_issue` and ref `ABC-123`

#### Scenario: Unknown project
- **WHEN** `add_todo` is called with project `Nowhere` and no project has that name
- **THEN** it answers a tool error with code `project_not_found` and field `project`, and no issue is added

#### Scenario: Deleted project
- **WHEN** `add_todo` is called with project `Gone`, a deleted project
- **THEN** it answers a tool error with code `project_deleted` and field `project`

### Requirement: Updating an issue
`update_todo` SHALL take `id` and `if_updated_at`, both required, and any of `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `parent_id` and `project`, a project's name. An omitted argument SHALL leave its field unchanged. Null SHALL clear `notes`, `priority`, `owed_to`, `due_on` and `snoozed_until`, make the issue top level for `parent_id`, and remove it from its project for `project`. `waiting_on` SHALL take null too, though only a status other than waiting clears it, as the store requires; null for `title`, `status`, `id` or `if_updated_at` SHALL be refused as invalid, naming it. `if_updated_at`, an RFC 3339 time with an offset, SHALL be passed to the store as the updated timestamp the agent read, so an issue changed since is refused as `issue_stale` naming `if_updated_at`. `project` SHALL be found by name as `add_todo` finds it.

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
- **WHEN** `update_todo` is called for an issue owed to Sam in a project, with high priority, with `{"owed_to":null,"project":null,"priority":null}` and its read time
- **THEN** the issue is owed to no one, is in no project, has priority none, and its other fields are unchanged
