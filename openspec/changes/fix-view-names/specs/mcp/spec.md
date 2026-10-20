## MODIFIED Requirements

### Requirement: Listing issues
`list_todos` SHALL take an optional `view`, a JSON object read exactly as `list-query` reads a view, so its keys, filters, sorting, paging and limits behave as they do for `--view` and the HTTP API. It SHALL return the issues the view selects with the same result `GET /api/issues` answers for that view: `items`, `total`, `page`, `per_page`, `total_pages` and the view as applied. Without a view it SHALL return the list's defaults. A `view` that is not an object, such as a string holding JSON, SHALL be refused as invalid, naming `view`. Its description SHALL name each field a view can filter issues on, with the operators each accepts, and each field it names SHALL be accepted in a filter.

#### Scenario: Default list
- **WHEN** `list_todos` is called with no arguments
- **THEN** it returns the open and waiting issues that are neither snoozed nor deleted, and the view as applied holds those defaults as filters

#### Scenario: Two filters
- **WHEN** `list_todos` is called with a view holding filters `status` `is` `waiting` and `person` `is` `Sam`
- **THEN** only waiting issues that wait on or are owed to Sam are returned

#### Scenario: Error about a filter
- **WHEN** `list_todos` is called with a view whose second filter is `priority` `is` `critical`
- **THEN** it answers a tool error with code `invalid`, field `filters[1]`, and `filter` holding index 1 and the detail alone

#### Scenario: View as a string
- **WHEN** `list_todos` is called with `{"view":"{\"per_page\":1}"}`
- **THEN** it answers a tool error with code `invalid` and field `view`

#### Scenario: Fields named in the description
- **WHEN** `list_todos` is called with a filter on each field its description names
- **THEN** none is refused for its field
