## MODIFIED Requirements

### Requirement: Tools
The server SHALL offer exactly fourteen tools: `list_todos`, `get_todo`, `add_todo`, `update_todo`, `add_comment`, `update_comment`, `add_link`, `remove_link`, `list_labels`, `add_label`, `remove_label`, `list_people`, `add_person` and `update_person`. Each SHALL have a description written for an agent, an input schema of type object that every call the tool accepts satisfies, and annotations marking it as touching nothing outside the list. `list_todos`, `get_todo`, `list_labels` and `list_people` SHALL be marked read-only. The write tools SHALL be marked not read-only, `add_todo`, `add_comment`, `add_link`, `add_label` and `add_person` as not destructive, since they only add, and `update_todo`, `update_comment`, `remove_link`, `remove_label` and `update_person` as destructive.

#### Scenario: Annotations
- **WHEN** the tools are listed
- **THEN** `list_todos`, `get_todo`, `list_labels` and `list_people` have `readOnlyHint` true; `add_todo`, `add_comment`, `add_link`, `add_label` and `add_person` have `readOnlyHint` false and `destructiveHint` false; `update_todo`, `update_comment`, `remove_link`, `remove_label` and `update_person` have `readOnlyHint` false and `destructiveHint` true; and every tool has `openWorldHint` false

### Requirement: Adding an issue
`add_todo` SHALL take `title`, required, and optionally `notes`, `status`, `priority`, `waiting_on` and `owed_to`, each a list of person ids, `due_on`, `snoozed_until`, `source`, `parent_id`, `project`, a project's name, `links`, a list of URLs or paths, `labels`, a list of label names, and `today`, a boolean that picks the issue for today. It SHALL add the issue, its links and its labels in one write, as the store adds one, so the store's rules and messages apply unchanged, and a label that is refused SHALL add nothing, not the issue and not the labels before it. Without `project`, the issue SHALL take its parent's project, as the store does. A `project` the store does not find by name SHALL be refused as `project_not_found`, naming `project`, and one that is deleted as `project_deleted`, naming `project`; in both cases nothing SHALL be added, and a write tool SHALL never create a project. Null for any argument SHALL be refused as invalid, naming it.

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

#### Scenario: Added with labels
- **WHEN** `add_todo` is called with title `Reply on ABC-123` and `labels` `["review", "billing"]`
- **THEN** the result is an open issue whose `labels` are `["review", "billing"]`, and both labels exist

#### Scenario: Bad label adds nothing
- **WHEN** `add_todo` is called with `labels` `["review", "two\nlines"]`
- **THEN** it answers a tool error with code `invalid` and field `labels` whose message names the label, no issue is added, and the label `review` is not created

### Requirement: Updating an issue
`update_todo` SHALL take `id` and `if_revision`, both required, and any of `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `today`, `parent_id`, `project`, a project's name, `add_labels` and `remove_labels`, lists of label names, `comment` and `source`. An omitted argument SHALL leave its field unchanged. `waiting_on` and `owed_to` SHALL take lists of person ids that replace who the issue waits on or is owed to, an empty list clearing either as null does. `add_labels` and `remove_labels` SHALL add and remove the named labels without replacing the issue's others, in the same write as the other changes and under the same `if_revision`, as the `labels` capability's Labels in an issue write requirement says, so a refused label leaves every field and label as it was; no argument SHALL replace the whole set of labels. Null SHALL clear `notes`, `priority`, `owed_to`, `due_on` and `snoozed_until`, make the issue top level for `parent_id`, and remove it from its project for `project`. `waiting_on` SHALL take null too, though only a status other than waiting clears it, as the store requires; null for `title`, `status`, `today`, `id`, `if_revision`, `add_labels`, `remove_labels`, `comment` or `source` SHALL be refused as invalid, naming it. `today` SHALL take `true` to pick the issue for today and `false` to unpick it. `if_revision`, a positive JSON integer no greater than 9007199254740991, SHALL be passed to the store as the revision the agent read, so an issue changed since is refused as `issue_stale` naming `if_revision`. `project` SHALL be found by name as `add_todo` finds it. `comment`, markdown text, SHALL be stored with the update as the store stores an update's comment. `source` SHALL name where the write came from, as Write entry point describes, and SHALL NOT change the issue's stored source.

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

#### Scenario: Labels with a change
- **WHEN** `update_todo` is called for issue 4, carrying `review`, with status `waiting`, `waiting_on` `[7]`, `add_labels` `["follow-up"]`, `remove_labels` `["review"]` and its read revision
- **THEN** the result is issue 4, waiting, carrying `follow-up` and not `review`, with a `revision` one greater, and its history holds one changeset for the write

#### Scenario: Labels only
- **WHEN** `update_todo` is called for issue 4 with `add_labels` `["billing"]` and its read revision
- **THEN** the result is issue 4 carrying `billing` and its other labels, with a greater `revision` and its fields unchanged

#### Scenario: Stale update with labels
- **WHEN** issue 4 is read, another label is then added to it, and `update_todo` is called with `add_labels` `["billing"]` and the `revision` first read
- **THEN** it answers a tool error with code `issue_stale` and field `if_revision`, and `billing` is not created

#### Scenario: Bad label changes nothing
- **WHEN** `update_todo` is called for issue 4 with status `done`, `add_labels` `["billing"]` and `remove_labels` `["nowhere"]`, and no label `nowhere` exists
- **THEN** it answers a tool error with code `label_not_found` and field `remove_labels` whose message names `nowhere`, issue 4 is not done, and `billing` is not created

#### Scenario: Same label in both lists
- **WHEN** `update_todo` is called with `add_labels` `["billing"]` and `remove_labels` `["Billing"]`
- **THEN** it answers a tool error with code `invalid` and field `remove_labels`, and nothing changes

### Requirement: Issue trail
An issue's trail SHALL list, oldest first, one entry for each write recorded in the issue's history that created, changed, deleted or restored it, added or removed one of its links, added or edited one of its comments that is not deleted, or added or removed one of its labels. Writes that only touched relations, and the deletion, restoration or purge of a comment, SHALL have no entry. Each entry SHALL carry `at`, the time of the write; `via`, its entry point, or an empty string when it gave none; `reason`, or an empty string; and `kind`, the first of `created`, `deleted`, `restored`, `changed`, `comment`, `comment_edited`, `link_added`, `link_removed` and `labels` that applies to the write, so a write that did several of these has one entry. A `created` or `changed` entry SHALL carry `fields`, mapping each field to `[old, new]`, as history does, for each of `title`, `status`, `priority`, `due_on`, `snoozed_until`, `waiting_on` and `owed_to` that the write set or changed, with people as objects of `id` and `name`, and `name` null for a person no longer stored; and `other`, the names of the other fields it changed among `notes`, `parent_id`, `project_id` and `today_since`, without their values. A `changed` entry whose write added a comment that is not deleted SHALL carry it as `comment`, with its `id` and `body`. A `comment` entry SHALL carry `comment` the same way, with its body as it now reads. A `comment_edited` entry SHALL carry `comment`, with its `id` and its `body` as `[old, new]`. A link entry SHALL carry the link's `ref` and `url`. Any entry whose write added or removed labels, whatever its `kind`, SHALL carry `labels`, an object of `added` and `removed`, each the label names the write put on or took off, and SHALL NOT carry `labels` when the write changed none.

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

#### Scenario: Label change in the trail
- **WHEN** `add_label` is called for issue 4 with `billing`, and `get_todo` is called for it with `history` true
- **THEN** the trail's last entry is `labels` with `labels` `{"added":["billing"],"removed":[]}`

#### Scenario: Labels with a change
- **WHEN** `update_todo` sets issue 4 to `waiting`, adds `follow-up` and removes `review` in one call
- **THEN** the trail holds one `changed` entry for the write, with `fields.status` from `open` to `waiting` and `labels` `{"added":["follow-up"],"removed":["review"]}`

## ADDED Requirements

### Requirement: Labels
`list_labels` SHALL take no arguments and answer `labels`, every label as an object of `name` and `open_issues`, ordered by name, with the same items `GET /api/labels` returns: `open_issues` counts the open, doing and waiting issues carrying the label, not counting deleted issues or someday ones. `add_label` SHALL take `id` and `label`, a label name, and add the label to the issue as the store adds one, creating it on first use. `remove_label` SHALL take `id` and `label` and take the label off the issue as the store does. Neither SHALL take `if_revision`, since neither replaces what another write set, and each SHALL take an optional `reason` and answer with the issue as `get_todo` reads it. A name the store refuses SHALL be refused as the store refuses it, naming `label`; removing a label that does not exist SHALL be `label_not_found` naming `label`. Null or a missing `id` or `label` SHALL be refused as invalid, naming it.

The three descriptions SHALL say how labels work, because a session sees nothing else: a label is created the first time it is added, so a misspelled name makes a new label and `list_labels` should be read first to reuse an existing one; names equal ignoring case, in any script, are one label (É and é, but not é and e) and the first spelling is kept; a name is one line of text with no control characters and no length limit; adding a label an issue has, or removing one it does not carry, changes nothing; and `add_todo` and `update_todo` take lists of labels so a change to several can be made in one guarded write.

#### Scenario: Listing labels
- **WHEN** `review` is on two open issues and a done one, `billing` is on none, and `list_labels` is called
- **THEN** the result's `labels` is `[{"name":"billing","open_issues":0},{"name":"review","open_issues":2}]`

#### Scenario: Same answer as the HTTP API
- **WHEN** `list_labels` is called and `GET /api/labels` is requested
- **THEN** the tool's `labels` equals the API's array

#### Scenario: Adding a label
- **WHEN** `add_label` is called for issue 4 with `follow-up` and no such label exists
- **THEN** the result is issue 4 whose `labels` include `follow-up`, and the label now exists

#### Scenario: Adding it again
- **WHEN** `add_label` is called for issue 4 with `Follow-Up` and it already carries `follow-up`
- **THEN** the result is issue 4 unchanged, with its `revision` as it was

#### Scenario: Removing a label
- **WHEN** `remove_label` is called for issue 4 with `follow-up`
- **THEN** the result's `labels` no longer include it, and `list_labels` still lists it

#### Scenario: Unknown label to remove
- **WHEN** `remove_label` is called with `nowhere` and no such label exists
- **THEN** it answers a tool error with code `label_not_found` and field `label` whose message names `nowhere`

#### Scenario: Malformed name
- **WHEN** `add_label` is called with a `label` holding a line break
- **THEN** it answers a tool error with code `invalid` and field `label`, and no label is created

#### Scenario: Filtering after labelling
- **WHEN** `add_label` is called for issue 4 with `review`, and `list_todos` is called with a `labels` filter `is_any` `["review"]`
- **THEN** the result holds issue 4, carrying `review`
