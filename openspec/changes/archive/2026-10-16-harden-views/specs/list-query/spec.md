## MODIFIED Requirements

### Requirement: View shape
A list SHALL be asked for with a view holding: `search`, a string; `filters`, a list of filters each with a `field`, an `operator` and a `value`; `sort`, with a `field` and a `direction` of `asc` or `desc`; `page`, counted from 1; and `perPage`. Every part SHALL be optional. As JSON, a view SHALL use exactly these keys, matched with their case, and each at most once in its object; any other key, a key in another case and a repeated key SHALL be rejected as invalid, naming the key. Filters SHALL all apply together, including several filters on the same field.

#### Scenario: Two filters
- **WHEN** issues are listed with filters `status` `is` `waiting` and `priority` `is` `high`
- **THEN** only waiting issues of high priority are returned

#### Scenario: Empty view
- **WHEN** a list is asked for with no view parts set
- **THEN** it returns what that list returns by default, in its default order

#### Scenario: Key in another case
- **WHEN** a list is asked for with the JSON view `{"PERPAGE":1}`
- **THEN** it is rejected as invalid, naming `PERPAGE`

#### Scenario: Repeated key
- **WHEN** a list is asked for with the JSON view `{"perPage":2,"perPage":3}`
- **THEN** it is rejected as invalid, naming `perPage`

### Requirement: Fields are fixed
Each list SHALL define the fields it can filter and sort by, and for each field the operators it accepts and the type of its value. A filter on a field the list does not define, an operator the field does not accept, a value of the wrong type or outside the field's allowed values, and a sort on a field that cannot be sorted SHALL each be rejected as invalid, naming the filter by its position and the field at fault. A value's type SHALL be its JSON type: a text, enum or date field SHALL take a string and not a number, and an id field SHALL take a whole number and not a string. Nothing in a view SHALL be ignored.

#### Scenario: Unknown field
- **WHEN** issues are listed with the filter `assignee` `is` `Sam`
- **THEN** it is rejected as invalid, naming the first filter and `assignee`, and no issues are returned

#### Scenario: Operator not allowed
- **WHEN** issues are listed with `status` `before` `2026-10-20`
- **THEN** it is rejected as invalid, naming `status` and `before`

#### Scenario: Value not allowed
- **WHEN** issues are listed with `priority` `is` `critical`
- **THEN** it is rejected as invalid, naming `priority`

#### Scenario: Number for a text field
- **WHEN** issues are listed with `person` `is` the number `5`
- **THEN** it is rejected as invalid, naming `person`

#### Scenario: String for an id field
- **WHEN** issues are listed with `project_id` `is` the string `"1"`
- **THEN** it is rejected as invalid, naming `project_id`

#### Scenario: Unsortable field
- **WHEN** issues are listed sorted by `labels`
- **THEN** it is rejected as invalid, naming the sort

### Requirement: Paging
`page` SHALL default to 1, with 0 meaning the same, and `perPage` to 0, which SHALL mean every match on one page. A negative `perPage` or `page` SHALL be rejected as invalid. A page past the last SHALL return no items and the same total, however large `page` and `perPage` are. A page SHALL hold every match it asks for, however many that is.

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
- **WHEN** 40,000 issues match and every match is asked for on one page
- **THEN** all 40,000 are returned with their labels and blockers

### Requirement: Page result
A list SHALL return its items together with the total number of records the view matched, the page, `perPage`, the number of pages, and the view as applied: with its defaults filled in as filters, its default sort if it had none, and its page. The number of pages SHALL be 1 or more when anything matched, for any `perPage`, and 0 when nothing did; with `perPage` 0 it SHALL be 1 when anything matched.

#### Scenario: Defaults shown
- **WHEN** issues are listed with an empty view
- **THEN** the returned view holds the filters `status` `isAny` `open` and `waiting`, `snoozed` `is` false and `deleted` `is` false, and the sort `priority` `asc`

#### Scenario: Huge perPage
- **WHEN** 3 issues match and `perPage` is 9223372036854775807
- **THEN** all 3 are returned, with 1 page

## ADDED Requirements

### Requirement: View limits
A view SHALL hold at most 100 filters, at most 500 values in one list filter, and at most 5,000 values across all its filters. A search SHALL be at most 500 characters and SHALL NOT hold a NUL character. A view over a limit SHALL be rejected as invalid, naming the key at fault, and a view within the limits SHALL run.

#### Scenario: Too many filters
- **WHEN** issues are listed with 101 filters
- **THEN** it is rejected as invalid, naming `filters`

#### Scenario: Too many values
- **WHEN** issues are listed with `project_id` `isAny` 501 ids
- **THEN** it is rejected as invalid, naming that filter

#### Scenario: Search too long
- **WHEN** issues are listed with a search of 501 characters
- **THEN** it is rejected as invalid, naming `search`

#### Scenario: NUL in a search
- **WHEN** issues are listed with a search holding a NUL character
- **THEN** it is rejected as invalid, naming `search`

#### Scenario: At the limits
- **WHEN** issues are listed with 100 filters, one of them `labels` `isAll` 500 labels, and a search of 500 characters
- **THEN** the list runs and returns the matching issues
