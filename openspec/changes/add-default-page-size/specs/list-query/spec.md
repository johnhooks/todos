## MODIFIED Requirements

### Requirement: Paging
`page` SHALL default to 1, with 0 meaning the same. `perPage` SHALL default to 30 when it is not given, so a list that grows does not come back whole unless asked for; `-1` SHALL mean every match on one page. A `perPage` of 0 or below `-1`, and a negative `page`, SHALL be rejected as invalid. A page past the last SHALL return no items and the same total, however large `page` and `perPage` are. A page SHALL hold every match it asks for, however many that is.

#### Scenario: Default page size
- **WHEN** 45 issues match and no `perPage` is given
- **THEN** the first 30 are returned, with total 45, `perPage` 30 and 2 pages

#### Scenario: Every match
- **WHEN** 45 issues match and `perPage` is `-1`
- **THEN** all 45 are returned, with 1 page

#### Scenario: Page size of 0
- **WHEN** a list is asked for with the JSON view `{"perPage":0}`
- **THEN** it is rejected as invalid, naming `perPage`

#### Scenario: Second page
- **WHEN** 45 issues match and page 2 is asked for with `perPage` 20
- **THEN** the 21st to 40th issues in sort order are returned, with total 45 and 3 pages

#### Scenario: Past the end
- **WHEN** 45 issues match and page 4 is asked for with `perPage` 20
- **THEN** no issues are returned, with total 45 and 3 pages

#### Scenario: Page too far to count
- **WHEN** 3 issues match and page 9223372036854775807 is asked for with `perPage` 2
- **THEN** no issues are returned, with total 3 and 2 pages

#### Scenario: Large page
- **WHEN** 40,000 issues match and `perPage` is `-1`
- **THEN** all 40,000 are returned with their labels and blockers

### Requirement: Page result
A list SHALL return its items together with the total number of records the view matched, the page, `perPage`, the number of pages, and the view as applied: with its defaults filled in as filters, its default sort if it had none, and its page. The number of pages SHALL be 1 or more when anything matched, for any `perPage`, and 0 when nothing did; with `perPage` `-1` it SHALL be 1 when anything matched.

#### Scenario: Defaults shown
- **WHEN** issues are listed with an empty view
- **THEN** the returned view holds the filters `status` `isAny` `open` and `waiting`, `snoozed` `is` false and `deleted` `is` false, and the sort `priority` `asc`

#### Scenario: Huge perPage
- **WHEN** 3 issues match and `perPage` is 9223372036854775807
- **THEN** all 3 are returned, with 1 page
