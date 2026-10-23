## MODIFIED Requirements

### Requirement: Request bodies
A request body SHALL be a JSON object using the command line's snake_case names: `title`, `notes`, `status`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until`, `today`, `someday`, `parent_id` and `project_id` for an issue, with `source` and `links` only when adding one; `name`, `description`, `status` and `target_on` for a project; `name`, `email`, `github`, `linear_id`, `slack_id`, `notes` and `private_notes` for a person. An issue's `waiting_on` and `owed_to` SHALL be arrays of person ids, and a person's `email`, `github`, `linear_id` and `slack_id` arrays of strings; an empty array SHALL clear any of them as null does. An issue's `today` and `someday` SHALL be booleans: `true` picks the issue for today or sets it aside for Someday, and `false` takes it out. Every write SHALL also accept `reason` and `via`, and a write that takes nothing else SHALL accept an absent body. A key the route does not take, a key given twice, a value of the wrong JSON type, a body that is not valid JSON, and a body that is not an object, null included, SHALL be refused as invalid, naming the key, before anything changes. In a patch, an omitted key SHALL leave its field unchanged and null SHALL clear it: an issue's `notes`, `priority`, `waiting_on`, `owed_to`, `due_on` and `snoozed_until`, its `parent_id`, making it top level, and its `project_id`; a project's `description` and `target_on`; a person's `email`, `github`, `linear_id`, `slack_id`, `notes` and `private_notes`. Null for a field that cannot be empty, such as `title`, `name` or `status`, and for `today` or `someday`, SHALL be refused as invalid, naming it. A body larger than 1 MiB SHALL be refused with status 413 and code `too_large`.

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
- **WHEN** an issue is patched with `{"today":null}`
- **THEN** the response is status 400 with code `invalid` and field `today`, and neither the issue nor its history changes

### Requirement: Responses
A response body SHALL be JSON using the command line's snake_case names and SHALL carry every field of the record: null for an absent time or id, such as `closed_at`, `deleted_at`, `checked_at`, `parent_id` or `project_id`; an empty string for empty text and for an absent date, such as `due_on`, `snoozed_until`, `today_since` or `someday_since`; `none` for an unset priority; and an empty array for an empty list. An issue's `waiting_on` and `owed_to` SHALL each be an array of people, each with `id` and `name`, and a person's `email`, `github`, `linear_id` and `slack_id` each an array of strings. Times SHALL be RFC 3339 in UTC, to the second. Text a row holds from before text was checked that is not valid UTF-8 SHALL be written with U+FFFD in place of each invalid byte, as the command line's `--json` writes it, so the row still reads. An issue read alone SHALL carry its parent, sub-issues, links, comments and relations. A list SHALL return `items`, `total`, `page`, `per_page`, `total_pages` and `view`, the view as applied. A write SHALL answer with the record it acted on: the comment for a comment write and the link for a link write, a removed link as it was; the issue, as it now reads, for an issue, label or relation write; the project, as it now reads, for a project write; and the person, as they now read, for a person write; with status 201 when it created an issue, comment, link, relation, project or person. A purge SHALL answer status 204 with no body.

#### Scenario: Adding an issue
- **WHEN** `POST /api/issues` is sent with `{"title":"  Write the plan ","priority":"high"}`
- **THEN** the response is status 201 with the issue titled `Write the plan`, status `open`, priority `high`, `parent_id` null, `today_since` and `someday_since` empty strings, and `labels`, `waiting_on` and `owed_to` empty arrays

#### Scenario: Adding a person
- **WHEN** `POST /api/people` is sent with `{"name":"Sam Lee","github":["@samlee"]}`
- **THEN** the response is status 201 with the person named `Sam Lee`, `github` `["samlee"]`, `email` an empty array, `notes` and `private_notes` empty strings, and `deleted_at` null

#### Scenario: Deleting a comment
- **WHEN** `DELETE /api/comments/12` is requested for a comment on issue 4
- **THEN** the response is status 200 with comment 12 and its body, and issue 4's comments no longer include it

#### Scenario: Adding a link
- **WHEN** `POST /api/issues/4/links` is sent with `{"url":"https://github.com/Acme/Repo/pull/12"}`
- **THEN** the response is status 201 with the link, of kind `github_pr` and ref `acme/repo#12`

#### Scenario: Purging an issue
- **WHEN** a deleted issue is purged with `POST /api/issues/{id}/purge`
- **THEN** the response is status 204 with no body, and `GET /api/issues/{id}` is status 404
