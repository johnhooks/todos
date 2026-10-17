## ADDED Requirements

### Requirement: Lists take a view
The Worker SHALL list issues, projects and history through a view that follows `list-query` in full: its shape, operators, fixed fields, default filters, sorting, paging, page result and limits. Each list SHALL have the fields, operators, value types, sorts and defaults given for it in `todo-store`, `projects` and `history`, except where the requirements below differ. Over HTTP a view SHALL be the `view` query parameter holding JSON, and the JSON text SHALL be read strictly, so a repeated key or a key in another case is rejected as invalid, naming it. Over RPC a view SHALL be an object; since a parsed object cannot show a repeated key, only its keys' case and its values' types are checked. Every list SHALL return `items`, `total`, `page`, `per_page`, `total_pages` and `view`, the view as applied.

#### Scenario: Two filters over HTTP
- **WHEN** `GET /api/issues` is asked with a view holding filters `status` `is` `waiting` and `priority` `is` `high`
- **THEN** only waiting issues of high priority are returned

#### Scenario: Repeated key over HTTP
- **WHEN** `GET /api/issues` is asked with the view `{"perPage":2,"perPage":3}`
- **THEN** the response is status 400 with code `invalid` and field `perPage`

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

### Requirement: Days in the configured time zone
The `TIME_ZONE` setting SHALL name the IANA time zone whose days the Worker uses: a date compared with a stored time SHALL mean that whole day in the zone, and the date a snooze is judged by SHALL be today's date in the zone. With no setting the zone SHALL be UTC. A name the runtime does not know SHALL make every request fail with an internal error, its cause logged, until the setting is fixed.

#### Scenario: Closed on a day in the zone
- **WHEN** `TIME_ZONE` is `America/Chicago`, an issue was closed at `2026-10-15T03:00:00Z`, and issues are listed with `closed_at` `on` `2026-10-14` and every status
- **THEN** the issue is returned, since it closed at 22:00 on 14 October in Chicago

#### Scenario: Snooze ends on the zone's date
- **WHEN** `TIME_ZONE` is `America/Chicago`, an issue is snoozed until `2026-10-15`, and issues are listed at `2026-10-15T03:00:00Z`
- **THEN** the issue is left out, since it is still 14 October in Chicago

#### Scenario: No setting
- **WHEN** `TIME_ZONE` is not set and issues are listed with `closed_at` `on` `2026-10-14`
- **THEN** the day runs from `2026-10-14T00:00:00Z` to `2026-10-15T00:00:00Z`

#### Scenario: Unknown zone
- **WHEN** `TIME_ZONE` is `Mars/Olympus_Mons`
- **THEN** `GET /healthz` fails with status 500 and code `internal`

### Requirement: Issue fields not yet available
The issue list SHALL NOT offer the `link` and `blocked` fields until the changes that port links and relations add them. A filter on either SHALL be rejected like a filter on any field the list does not define.

#### Scenario: Link filter
- **WHEN** issues are listed with the filter `link` `is` `acme/repo#12`
- **THEN** it is rejected as invalid, naming the first filter and `link`

## MODIFIED Requirements

### Requirement: Case ignored for ASCII letters
Where `list-query`, `todo-store`, `projects` and `labels` say case is ignored for letters of any script, in unique names, in search, in the `person` and `labels` filters and in the `title` and `name` sorts, the Worker SHALL ignore case for ASCII letters only. Other letters SHALL compare as written.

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

## REMOVED Requirements

### Requirement: Listing stand-in
**Reason**: Lists take a view, so the stand-in parameters are replaced.
**Migration**: Pass the same choices as a view in `?view=` over HTTP or as the view object over RPC: `status` as a `status` `isAny` filter, `project_id` as a `project_id` `is` filter, and `page` and `per_page` as `page` and `perPage`.
