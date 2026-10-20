## MODIFIED Requirements

### Requirement: Lists take a view
`GET /api/issues`, `GET /api/projects`, `GET /api/history` and `GET /api/issues/{id}/history` SHALL take a view as the `view` query parameter holding JSON, read as the command line's `--view` is read, so a repeated key or a key in another case is refused as invalid, naming it. `GET /api/issues/{id}/history` SHALL add `issue_id` `is` the issue to the view's filters only when an identical constraint is not already present, so its returned view can be reused without accumulating filters. Other caller filters SHALL remain intact. A list route SHALL refuse any other query parameter, and `view` given more than once, as invalid, naming it. `GET /api/labels` SHALL refuse any query parameter.

#### Scenario: Two filters
- **WHEN** `GET /api/issues` is asked with a view holding filters `status` `is` `waiting` and `priority` `is` `high`
- **THEN** only waiting issues of high priority are returned

#### Scenario: Other query parameter
- **WHEN** `GET /api/issues?status=done` is requested
- **THEN** the response is status 400 with code `invalid` and field `status`

#### Scenario: Issue history through a view
- **WHEN** an issue has two changesets and `GET /api/issues/{id}/history` is asked with the view `{"sort":{"field":"at","direction":"desc"},"per_page":1}`
- **THEN** the newer changeset is returned, with total 2 and 2 pages

#### Scenario: Reusing issue history's view
- **WHEN** the view returned by `GET /api/issues/{id}/history` is sent back with a different page
- **THEN** the issue constraint is not added again, and the filter count and matching total remain unchanged, including when the returned view already holds 100 filters
