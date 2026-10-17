## ADDED Requirements

### Requirement: Ported reads
The Worker SHALL read what `todo-store`, `issue-links`, `issue-relations`, `projects` and `labels` describe. An issue's detail SHALL hold its links, each with `id`, `kind`, `ref`, `url`, `title`, `state`, `detail`, `checked_at` and `created_at`, and its relations from its own side, each with `kind`, `issue_id`, `title` and `status`, leaving out relations to deleted issues. A project SHALL be read by id, deleted or not, with its open and closed issue counts, or found by its name ignoring case, deleted or not. Labels SHALL be listed with `name` and `open_issues`, the open and waiting live issues carrying each, ordered by name.

#### Scenario: Relations from each side
- **WHEN** issue 4 blocks issue 7
- **THEN** issue 4's detail lists `blocks` issue 7 and issue 7's detail lists `blocked_by` issue 4, each with the other's title and status

#### Scenario: Relation to a deleted issue
- **WHEN** issue 4 blocks issue 7 and issue 4 is deleted
- **THEN** issue 7's detail lists no relation until issue 4 is restored

#### Scenario: Project by name
- **WHEN** a project named `Launch` is deleted and `GET /api/projects/named/launch` is requested
- **THEN** the deleted project is returned with its deleted time

#### Scenario: Label counts
- **WHEN** label `review` is on an open issue, a done issue and a deleted open issue
- **THEN** `GET /api/labels` lists `review` with `open_issues` 1

### Requirement: Home directory for paths
The `HOME` setting SHALL name the owner's home directory, since the Worker has none of its own. A link given as a `~/` path SHALL have as its ref that path under `HOME`, made absolute and clean, as `issue-links` requires. With no `HOME` setting, a `~/` path SHALL be rejected as invalid, naming the input and saying to give an absolute path. Absolute paths and `file://` URLs SHALL need no setting.

#### Scenario: Path under home
- **WHEN** `HOME` is `/Users/sam` and a link `~/notes/../plans/q4.md` is added
- **THEN** its kind is `file` and its ref is `/Users/sam/plans/q4.md`

#### Scenario: No home set
- **WHEN** `HOME` is not set and a link `~/notes/q4.md` is added
- **THEN** it is rejected as invalid, and `/Users/sam/notes/q4.md` is accepted

## MODIFIED Requirements

### Requirement: Ported writes
The Worker SHALL perform every write `todo-store`, `issue-links`, `issue-relations`, `projects`, `labels` and `history` describe, including their text and date rules: adding and updating issues, moving them between parents, deleting, restoring and purging issues, comments and projects, adding comments, adding and removing labels, links and relations, and adding and updating projects. It SHALL record each write's history in the same transaction, with its entry point and reason when given, so both are stored or neither is, and a purge SHALL erase history as `history` requires. A write that changes nothing SHALL write nothing. Where those specs differ from the Worker, the requirements below apply.

#### Scenario: Sub-issue takes its parent's project
- **WHEN** an issue is added under a parent that belongs to a project, naming no project of its own
- **THEN** it belongs to the parent's project, and naming no project with null leaves it in none

#### Scenario: Update that changes nothing
- **WHEN** an issue is updated with the values it already has
- **THEN** its updated time stays the same and no changeset is recorded

#### Scenario: Label added twice
- **WHEN** a label is added to an issue that already has it in another case
- **THEN** the issue keeps one label in its first spelling and only the first add is recorded

#### Scenario: Rejected write
- **WHEN** a write is rejected, such as a comment that is only invisible characters
- **THEN** nothing it would have changed is stored and no changeset is recorded

#### Scenario: Links with a new issue
- **WHEN** an issue is added with two links of the same ref
- **THEN** it is rejected, and neither the issue nor any link is stored

#### Scenario: Blocking loop through a deleted issue
- **WHEN** issue 1 blocks issue 2, issue 2 blocks issue 3, issue 2 is deleted, and issue 3 is made to block issue 1
- **THEN** it is rejected as a conflict, and relations, update times and history are unchanged

#### Scenario: Delete and restore a sub-tree
- **WHEN** an issue with a sub-issue is deleted, a second sub-issue having been deleted earlier, and the issue is then restored
- **THEN** the issue and the sub-issue that went with it come back, and the earlier one stays deleted

#### Scenario: Purge erases history
- **WHEN** a deleted issue is purged
- **THEN** it, its sub-issues, comments, links, label assignments and relations are gone, their changes are erased, and a changeset left empty is removed

### Requirement: Case ignored for ASCII letters
Where `list-query`, `todo-store`, `projects` and `labels` say case is ignored for letters of any script, in unique names, in finding a project by name, in search, in the `person` and `labels` filters and in the `title` and `name` sorts, the Worker SHALL ignore case for ASCII letters only. Other letters SHALL compare as written.

#### Scenario: Name in another case
- **WHEN** a project named `Launch` exists and a project named `launch` is added
- **THEN** it is rejected as a conflict on `name`

#### Scenario: Letters outside ASCII
- **WHEN** a project named `Équipe` exists and a project named `équipe` is added
- **THEN** both are kept, as different names

#### Scenario: Search ignoring case
- **WHEN** issues are listed with the search `PLAN`
- **THEN** an issue titled `Write the plan` is returned

#### Scenario: Label filter ignoring case
- **WHEN** issues are listed with `labels` `isAny` `review`
- **THEN** an issue labelled `Review` is returned

#### Scenario: Project found by name ignoring case
- **WHEN** a project named `Launch` exists and `GET /api/projects/named/LAUNCH` is requested
- **THEN** the project is returned

### Requirement: HTTP API
The Worker SHALL serve, besides the lists below:
- issues: `POST /api/issues`, `GET`, `PATCH` and `DELETE /api/issues/:id`, and `POST /api/issues/:id/restore` and `/purge`;
- comments: `POST /api/issues/:id/comments`, `DELETE /api/comments/:id`, and `POST /api/comments/:id/restore` and `/purge`;
- labels: `PUT` and `DELETE /api/issues/:id/labels/:name`, and `GET /api/labels`;
- links: `POST /api/issues/:id/links` with `url`, and `DELETE /api/issues/:id/links` with `link`, a URL, path or ref;
- relations: `POST /api/issues/:id/relations` with `kind`, one of `blocks`, `blocked_by`, `related` or `duplicate_of`, and `issue_id`, and `DELETE /api/issues/:id/relations/:other`;
- projects: `POST /api/projects`, `GET`, `PATCH` and `DELETE /api/projects/:id`, `POST /api/projects/:id/restore` and `/purge`, and `GET /api/projects/named/:name`;
- history: `GET /api/issues/:id/history`.

 Request and response bodies SHALL be JSON using the command line's snake_case field names. Nullable response fields SHALL use null when absent; empty notes and source SHALL use empty strings, and unset priority SHALL use `none`. In an issue patch, null SHALL clear `notes`, `priority`, `waiting_on`, `owed_to`, `due_on`, `snoozed_until` and `project_id`; it SHALL NOT clear required `title` or `status`. Omitted fields SHALL stay unchanged. Request bodies SHALL reject unknown or unsupported fields as invalid, naming the field, before applying any changes. In particular, `source` and `links` are accepted on issue creation but are not edits; links change through their own routes. Label writes SHALL accept an optional JSON object containing `reason`; an absent body SHALL remain valid, and a supplied malformed body or invalid reason SHALL be rejected. A field of the wrong JSON type SHALL be rejected as invalid, naming it. A path id SHALL be a whole number above 0 written in decimal digits; any other form, such as `0x10`, `1e1` or `01`, SHALL be rejected as invalid, naming `id`, never read as another id. `GET /api/issues/:id/history` SHALL take a view as the history list does, with `issue_id` `is` the issue added to its filters. Every write SHALL accept the body's `reason`, record it with `api` as its entry point, and answer with the record as it now reads: the issue for issue, comment, label, link and relation writes, and the project for project writes, with status 201 when it created an issue, comment, link, relation or project. A purge SHALL answer status 204 with no body, as nothing is left to read.

#### Scenario: Adding an issue
- **WHEN** `POST /api/issues` is sent with `{"title":"  Write the plan ","priority":"high"}`
- **THEN** the response is status 201 with the issue titled `Write the plan`, status `open`, priority `high` and no labels

#### Scenario: Wrong JSON type
- **WHEN** `POST /api/issues` is sent with `project_id` as the string `"1"`
- **THEN** the response is status 400 with code `invalid` and field `project_id`

#### Scenario: Path id in another form
- **WHEN** issue 16 exists and `GET /api/issues/0x10` is requested
- **THEN** the response is status 400 with code `invalid` and field `id`

#### Scenario: Issue history through a view
- **WHEN** an issue has two changesets and `GET /api/issues/:id/history` is asked with the view `{"sort":{"field":"at","direction":"desc"},"perPage":1}`
- **THEN** the newer changeset is returned, with total 2 and 2 pages

#### Scenario: Entry point recorded
- **WHEN** an issue is patched over HTTP with `reason` `shipped`
- **THEN** its history holds a changeset with entry point `api` and reason `shipped`

#### Scenario: Clear notes and priority
- **WHEN** an issue with notes and high priority is patched with `{"notes":null,"priority":null}`
- **THEN** its notes are empty, its priority is `none`, omitted fields stay unchanged, and history records both cleared values

#### Scenario: Unsupported edit
- **WHEN** an issue is patched with a valid title change and unsupported `source`
- **THEN** the response is status 400 with code `invalid` and field `source`, and neither the issue nor its history changes

#### Scenario: Moving to another parent
- **WHEN** an issue is patched with `parent_id` naming another live issue
- **THEN** it becomes that issue's sub-issue, and patching `parent_id` to null makes it top level again

#### Scenario: Adding a link
- **WHEN** `POST /api/issues/:id/links` is sent with `{"url":"https://github.com/Acme/Repo/pull/12"}`
- **THEN** the response is status 201 with the issue, whose links hold one of kind `github_pr` and ref `acme/repo#12`

#### Scenario: Purging an issue
- **WHEN** a deleted issue is purged with `POST /api/issues/:id/purge`
- **THEN** the response is status 204 and `GET /api/issues/:id` is status 404

#### Scenario: Label reason
- **WHEN** a label is added or removed over HTTP with a JSON body holding `reason`
- **THEN** its changeset records that reason and entry point `api`

#### Scenario: Invalid label metadata
- **WHEN** a label write supplies malformed JSON or an invalid reason
- **THEN** the response is status 400 and labels and history remain unchanged

### Requirement: Lists take a view
The Worker SHALL list issues, projects and history through a view that follows `list-query` in full: its shape, operators, fixed fields, default filters, sorting, paging, page result and limits. Each list SHALL have the fields, operators, value types, sorts and defaults given for it in `todo-store`, `issue-relations`, `projects` and `history`, including the issue list's `link` and `blocked` fields, except where the requirements below differ. Every listed issue SHALL carry `blocked_by`, the ids of the live open or waiting issues blocking it. Over HTTP a view SHALL be the `view` query parameter holding JSON, and the JSON text SHALL be read strictly, so a repeated key or a key in another case is rejected as invalid, naming it. A list route SHALL refuse any other query parameter, and `view` given more than once, as invalid, naming it, rather than ignore it. Over RPC a view SHALL be an object; since a parsed object cannot show a repeated key, only its keys' case and its values' types are checked. Every list SHALL return `items`, `total`, `page`, `per_page`, `total_pages` and `view`, the view as applied.

#### Scenario: Blocked issues
- **WHEN** issue 4 blocks issue 7, both open, and issues are listed with `blocked` `is` true
- **THEN** issue 7 is returned with `blocked_by` holding 4, and closing issue 4 leaves the same list empty

#### Scenario: Filter by link
- **WHEN** an issue links `https://github.com/acme/repo/pull/12` and issues are listed with `link` `is` `Acme/Repo#012`
- **THEN** that issue is returned

#### Scenario: Two filters over HTTP
- **WHEN** `GET /api/issues` is asked with a view holding filters `status` `is` `waiting` and `priority` `is` `high`
- **THEN** only waiting issues of high priority are returned

#### Scenario: Repeated key over HTTP
- **WHEN** `GET /api/issues` is asked with the view `{"perPage":2,"perPage":3}`
- **THEN** the response is status 400 with code `invalid` and field `perPage`

#### Scenario: Other query parameter
- **WHEN** `GET /api/issues?status=done` is requested
- **THEN** the response is status 400 with code `invalid` and field `status`

#### Scenario: Key in another case over RPC
- **WHEN** issues are listed over RPC with the view object `{"PERPAGE":1}`
- **THEN** it is rejected as invalid, naming `PERPAGE`

#### Scenario: Defaults shown
- **WHEN** issues are listed with no view
- **THEN** the returned view holds the filters `status` `isAny` `open` and `waiting`, `snoozed` `is` false and `deleted` `is` false, and the sort `priority` `asc`

#### Scenario: History of one issue
- **WHEN** history is listed with the view filter `issue_id` `is` an issue's id
- **THEN** a page of that issue's changesets is returned, oldest first, counting changesets rather than changes

#### Scenario: Page too far to count
- **WHEN** 3 issues match and page 9223372036854775807 is asked for with `perPage` 2
- **THEN** no issues are returned, with total 3 and 2 pages

## REMOVED Requirements

### Requirement: Issue fields not yet available
**Reason**: Links and relations are ported, so the issue list offers `link` and `blocked`.
**Migration**: None; filters on those fields that were refused now run.
