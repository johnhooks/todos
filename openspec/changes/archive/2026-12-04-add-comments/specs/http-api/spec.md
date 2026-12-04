## MODIFIED Requirements

### Requirement: Routes
The server SHALL offer every operation of the store, each running that operation so its rules and messages apply unchanged:
- issues: `GET` and `POST /api/issues`, `GET`, `PATCH` and `DELETE /api/issues/{id}`, `POST /api/issues/{id}/restore` and `/purge`, and `GET /api/issues/{id}/history`;
- comments: `POST /api/issues/{id}/comments` with `body`, `PATCH /api/comments/{id}` with `body`, `DELETE /api/comments/{id}`, and `POST /api/comments/{id}/restore` and `/purge`;
- labels: `PUT` and `DELETE /api/issues/{id}/labels/{name}`, and `GET /api/labels`;
- links: `POST /api/issues/{id}/links` with `url`, and `DELETE /api/issues/{id}/links` with `link`, a URL, path or ref;
- relations: `POST /api/issues/{id}/relations` with `kind`, one of `blocks`, `blocked_by`, `related` or `duplicate_of`, and `issue_id`, and `DELETE /api/issues/{id}/relations/{other}`;
- projects: `GET` and `POST /api/projects`, `GET`, `PATCH` and `DELETE /api/projects/{id}`, `POST /api/projects/{id}/restore` and `/purge`, and `GET /api/projects/named/{name}`, finding a project by name as the store does;
- people: `GET` and `POST /api/people`, `GET`, `PATCH` and `DELETE /api/people/{id}`, `POST /api/people/{id}/restore` and `/purge`, and `GET /api/people/named/{name}`, finding a person by name as the store does;
- history: `GET /api/history`.

A path under `/api/`, or `/healthz`, that the server does not have SHALL answer status 404 with code `not_found`, and such a path it has, asked with a method it does not take, status 405 with code `method_not_allowed` and an `Allow` header naming the methods it takes. Every other path SHALL belong to the pages, which answer it as `web` describes.

#### Scenario: Unknown path
- **WHEN** `GET /api/nowhere` is requested
- **THEN** the response is status 404 with code `not_found` and a message naming the path

#### Scenario: Wrong method
- **WHEN** `PUT /api/issues/1` or `POST /healthz` is requested
- **THEN** the response is status 405 with code `method_not_allowed`, and `POST /api/labels` names `GET, HEAD` in its `Allow` header

#### Scenario: Path outside the API
- **WHEN** `GET /nowhere` is requested
- **THEN** the pages answer it, not the JSON error shape

#### Scenario: Store rules apply
- **WHEN** `POST /api/issues` is sent with the title `" "`
- **THEN** the response is status 400 with code `invalid`, field `title` and the store's message `Title is required.`

#### Scenario: Label name with a slash
- **WHEN** `PUT /api/issues/4/labels/team%2Fbackend` is requested
- **THEN** issue 4 gains the label `team/backend`

#### Scenario: Editing a comment over HTTP
- **WHEN** `PATCH /api/comments/12` is sent with `{"body":"QA on Friday"}`
- **THEN** the response is status 200 with comment 12, that body and `edited_at` set

### Requirement: Request bodies
A request body SHALL be a JSON object using the command line's snake_case names: `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `today`, `parent_id` and `project_id` for an issue, with `source` and `links` only when adding one and `comment` only when patching one; `name`, `description`, `status` and `target_on` for a project; `name`, `email`, `github`, `linear_id`, `slack_id`, `notes` and `private_notes` for a person. An issue's `waiting_on` and `owed_to` SHALL be arrays of person ids, and a person's `email`, `github`, `linear_id` and `slack_id` arrays of strings; an empty array SHALL clear any of them as null does. An issue's `today` SHALL be a boolean: `true` picks the issue for today, and `false` unpicks it. An issue patch's `comment` SHALL be markdown text stored with the patch as the store stores an update's comment. Every write SHALL also accept `reason` and `via`, and a write that takes nothing else SHALL accept an absent body. A key the route does not take, a key given twice, a value of the wrong JSON type, a body that is not valid JSON, and a body that is not an object, null included, SHALL be refused as invalid, naming the key, before anything changes. In a patch, an omitted key SHALL leave its field unchanged and null SHALL clear it: an issue's `notes`, `priority`, `waiting_on`, `owed_to`, `due_on` and `snoozed_until`, its `parent_id`, making it top level, and its `project_id`; a project's `description` and `target_on`; a person's `email`, `github`, `linear_id`, `slack_id`, `notes` and `private_notes`. Null for a field that cannot be empty, such as `title`, `name` or `status`, and for `today` and `comment`, SHALL be refused as invalid, naming it. A body larger than 1 MiB SHALL be refused with status 413 and code `too_large`.

#### Scenario: Unsupported edit
- **WHEN** an issue is patched with a new `title` and `source`
- **THEN** the response is status 400 with code `invalid` and field `source`, and neither the issue nor its history changes

#### Scenario: Repeated key
- **WHEN** `POST /api/issues` is sent with `{"title":"a","title":"b"}`
- **THEN** the response is status 400 with code `invalid` and field `title`

#### Scenario: Wrong JSON type
- **WHEN** `POST /api/issues` is sent with `project_id` as the string `"1"`
- **THEN** the response is status 400 with code `invalid` and field `project_id`

#### Scenario: Clearing with null
- **WHEN** an issue with notes, high priority and a parent is patched with `{"notes":null,"priority":null,"parent_id":null}`
- **THEN** its notes are empty, its priority is `none`, it is top level, and its other fields are unchanged

#### Scenario: Clearing a person's identity
- **WHEN** a person with a GitHub login and an email is patched with `{"github":null}` or `{"github":[]}`
- **THEN** they have no GitHub login and keep the email

#### Scenario: Null for a required field
- **WHEN** an issue is patched with `{"title":null}`
- **THEN** the response is status 400 with code `invalid` and field `title`

#### Scenario: Null status on creation
- **WHEN** an issue or project is created with `status` explicitly null
- **THEN** the response is status 400 with code `invalid` and field `status`, and no record or history is written; omitting `status` still uses the default

#### Scenario: People by id
- **WHEN** `POST /api/issues` is sent with `{"title":"Review acme/repo#12","status":"waiting","waiting_on":[3]}` and person 3 is `Sam Lee`
- **THEN** the response is status 201 with `waiting_on` `[{"id":3,"name":"Sam Lee"}]` and `owed_to` an empty array

#### Scenario: Person by name in a body
- **WHEN** `POST /api/issues` is sent with `{"title":"Send the notes","owed_to":["Sam Lee"]}`
- **THEN** the response is status 400 with code `invalid` and field `owed_to`, and nothing is added

#### Scenario: A second email
- **WHEN** a person with the email `sam@example.com` is patched with `{"email":["sam@example.com","sam@home.example"]}`
- **THEN** the response is status 200 with `email` `["sam@example.com","sam@home.example"]`

#### Scenario: An identity as a string
- **WHEN** `POST /api/people` is sent with `{"name":"Sam Lee","github":"samlee"}`
- **THEN** the response is status 400 with code `invalid` and field `github`, and no person is added

#### Scenario: Picking with a patch
- **WHEN** open issue 4 is patched with `{"today":true}` on 2026-10-23
- **THEN** the response is status 200 with `today_since` `2026-10-23`

#### Scenario: Null for today
- **WHEN** an issue is patched with `{"today":null}`, or added with it
- **THEN** the response is status 400 with code `invalid` and field `today`, and nothing is written

#### Scenario: Patch with a comment
- **WHEN** open issue 4 is patched with `{"status":"done","comment":"Shipped in 2.7.0","reason":"released"}`
- **THEN** the response is status 200 with issue 4 done, and its newest comment carries body `Shipped in 2.7.0` and a `change` with reason `released`

#### Scenario: Comment when adding
- **WHEN** `POST /api/issues` is sent with `{"title":"a","comment":"b"}`
- **THEN** the response is status 400 with code `invalid` and field `comment`, and nothing is added

### Requirement: Responses
A response body SHALL be JSON using the command line's snake_case names and SHALL carry every field of the record: null for an absent time or id, such as `closed_at`, `deleted_at`, `checked_at`, `parent_id` or `project_id`; an empty string for empty text and for an absent date, such as `due_on`, `snoozed_until` or `today_since`; `none` for an unset priority; and an empty array for an empty list. An issue's `waiting_on` and `owed_to` SHALL each be an array of people, each with `id` and `name`, and a person's `email`, `github`, `linear_id` and `slack_id` each an array of strings. Every issue SHALL carry `comment_count`. A comment SHALL carry `edited_at`, the time of its last edit or null, `via`, the entry point of the write that added it, and `change`: null for a free comment, and for an attached one an object of `reason` and `fields`, mapping each issue field the write changed to `[old, new]` as a history change does. Times SHALL be RFC 3339 in UTC, to the second. Text a row holds from before text was checked that is not valid UTF-8 SHALL be written with U+FFFD in place of each invalid byte, as the command line's `--json` writes it, so the row still reads. An issue read alone SHALL carry its parent, sub-issues, links, comments, oldest first, and relations, and its time doing: `doing_since`, when its current stretch of doing began, or null when it is not doing, and `doing_seconds`, its time doing in all, in whole seconds. A list SHALL return `items`, `total`, `page`, `per_page`, `total_pages` and `view`, the view as applied. A write SHALL answer with the record it acted on: the comment for a comment write and the link for a link write, a removed link as it was; the issue, as it now reads, for an issue, label or relation write; the project, as it now reads, for a project write; and the person, as they now read, for a person write; with status 201 when it created an issue, comment, link, relation, project or person. A purge SHALL answer status 204 with no body.

#### Scenario: Adding an issue
- **WHEN** `POST /api/issues` is sent with `{"title":"  Write the plan ","priority":"high"}`
- **THEN** the response is status 201 with the issue titled `Write the plan`, status `open`, priority `high`, `parent_id` null, `today_since` an empty string, `comment_count` 0, and `labels`, `waiting_on` and `owed_to` empty arrays

#### Scenario: Adding a person
- **WHEN** `POST /api/people` is sent with `{"name":"Sam Lee","github":["@samlee"]}`
- **THEN** the response is status 201 with the person named `Sam Lee`, `github` `["samlee"]`, `email` an empty array, `notes` and `private_notes` empty strings, and `deleted_at` null

#### Scenario: Deleting a comment
- **WHEN** `DELETE /api/comments/12` is requested for a comment on issue 4
- **THEN** the response is status 200 with comment 12 and its body, and issue 4's comments no longer include it

#### Scenario: Free comment
- **WHEN** `POST /api/issues/4/comments` is sent with `{"body":"Pinged Sam","via":"cli"}`
- **THEN** the response is status 201 with the comment, `via` `cli` and `change` null

#### Scenario: Adding a link
- **WHEN** `POST /api/issues/4/links` is sent with `{"url":"https://github.com/Acme/Repo/pull/12"}`
- **THEN** the response is status 201 with the link, of kind `github_pr` and ref `acme/repo#12`

#### Scenario: Purging an issue
- **WHEN** a deleted issue is purged with `POST /api/issues/{id}/purge`
- **THEN** the response is status 204 with no body, and `GET /api/issues/{id}` is status 404

#### Scenario: Time doing
- **WHEN** issue 4 was `doing` for 30 minutes, is set to `doing` again at 2026-10-23T16:00:00Z, and `GET /api/issues/4` is requested at 2026-10-23T17:00:00Z
- **THEN** the response carries `doing_since` `2026-10-23T16:00:00Z` and `doing_seconds` 5400

### Requirement: Patching from the version read
`PATCH /api/issues/{id}`, `PATCH /api/comments/{id}` and `PATCH /api/people/{id}` SHALL accept optional `if_revision`, a JSON integer from 1 through 9007199254740991, passed exactly to the store. Null, strings, booleans, fractions, zero, negative and out-of-range values SHALL be refused as invalid naming `if_revision`. For a comment it SHALL be the revision of the comment's issue. An issue revision mismatch, for an issue or a comment patch, SHALL answer status 409 with code `issue_stale`, and a person mismatch with code `person_stale`, each with field `if_revision`. The HTTP client SHALL send the expected revision whenever supplied, preserve omission otherwise, and decode returned revisions without losing precision. Legacy `if_updated_at` SHALL be rejected as an unsupported field, even if `if_revision` is also supplied.

#### Scenario: Stale patch
- **WHEN** an issue is patched with a different revision from the stored one
- **THEN** the response is status 409 with code `issue_stale` and field `if_revision`

#### Scenario: Stale person patch
- **WHEN** a person is patched with a different revision from the stored one
- **THEN** the response is status 409 with code `person_stale` and field `if_revision`

#### Scenario: Invalid revision on the wire
- **WHEN** any of the patch routes receives a non-integer, null, nonpositive or out-of-range `if_revision`
- **THEN** it returns status 400 with code `invalid` and field `if_revision`

#### Scenario: Read time that is not a time
- **WHEN** an issue is patched with `{"if_updated_at":"yesterday"}`
- **THEN** the response is status 400 with code `invalid` and field `if_updated_at` because the legacy field is unsupported

#### Scenario: Legacy precondition rejected
- **WHEN** any of the patch routes receives `if_updated_at`
- **THEN** it returns status 400 with code `invalid` naming `if_updated_at`, without writing

#### Scenario: Stale comment patch
- **WHEN** comment 12 on issue 4 is patched with a revision issue 4 no longer has
- **THEN** the response is status 409 with code `issue_stale` and field `if_revision`, and comment 12 is unchanged
