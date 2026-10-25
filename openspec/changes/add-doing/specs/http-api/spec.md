## MODIFIED Requirements

### Requirement: Responses
A response body SHALL be JSON using the command line's snake_case names and SHALL carry every field of the record: null for an absent time or id, such as `closed_at`, `deleted_at`, `checked_at`, `parent_id` or `project_id`; an empty string for empty text and for an absent date, such as `due_on`, `snoozed_until` or `today_since`; `none` for an unset priority; and an empty array for an empty list. An issue's `waiting_on` and `owed_to` SHALL each be an array of people, each with `id` and `name`, and a person's `email`, `github`, `linear_id` and `slack_id` each an array of strings. Times SHALL be RFC 3339 in UTC, to the second. Text a row holds from before text was checked that is not valid UTF-8 SHALL be written with U+FFFD in place of each invalid byte, as the command line's `--json` writes it, so the row still reads. An issue read alone SHALL carry its parent, sub-issues, links, comments and relations, and its time doing: `doing_since`, when its current stretch of doing began, or null when it is not doing, and `doing_seconds`, its time doing in all, in whole seconds. A list SHALL return `items`, `total`, `page`, `per_page`, `total_pages` and `view`, the view as applied. A write SHALL answer with the record it acted on: the comment for a comment write and the link for a link write, a removed link as it was; the issue, as it now reads, for an issue, label or relation write; the project, as it now reads, for a project write; and the person, as they now read, for a person write; with status 201 when it created an issue, comment, link, relation, project or person. A purge SHALL answer status 204 with no body.

#### Scenario: Adding an issue
- **WHEN** `POST /api/issues` is sent with `{"title":"  Write the plan ","priority":"high"}`
- **THEN** the response is status 201 with the issue titled `Write the plan`, status `open`, priority `high`, `parent_id` null, `today_since` an empty string, and `labels`, `waiting_on` and `owed_to` empty arrays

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

#### Scenario: Time doing
- **WHEN** issue 4 was `doing` for 30 minutes, is set to `doing` again at 2026-10-23T16:00:00Z, and `GET /api/issues/4` is requested at 2026-10-23T17:00:00Z
- **THEN** the response carries `doing_since` `2026-10-23T16:00:00Z` and `doing_seconds` 5400
