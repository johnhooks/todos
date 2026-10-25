# list-query Specification

## Purpose

A view describes which records a list returns, in what order and which page of them. One shape, inspired by WordPress DataViews and named in the snake_case of the rest of the JSON, serves the store, the command line and the MCP and web layers, so a filter written once means the same thing everywhere.

## Requirements

### Requirement: View shape
A list SHALL be asked for with a view holding: `search`, a string; `filters`, a list of filters each with a `field`, an `operator` and a `value`; `sort`, with a `field` and a `direction` of `asc` or `desc`; `page`, counted from 1; and `per_page`. Every part SHALL be optional. As JSON, a view SHALL use exactly these keys, matched with their case, and each at most once in its object; any other key, a key in another case and a repeated key SHALL be rejected as invalid, naming the key. Filters SHALL all apply together, including several filters on the same field.

#### Scenario: Two filters
- **WHEN** issues are listed with filters `status` `is` `waiting` and `priority` `is` `high`
- **THEN** only waiting issues of high priority are returned

#### Scenario: Empty view
- **WHEN** a list is asked for with no view parts set
- **THEN** it returns what that list returns by default, in its default order

#### Scenario: Key in another case
- **WHEN** a list is asked for with the JSON view `{"PER_PAGE":1}`
- **THEN** it is rejected as invalid, naming `PER_PAGE`

#### Scenario: Repeated key
- **WHEN** a list is asked for with the JSON view `{"per_page":2,"per_page":3}`
- **THEN** it is rejected as invalid, naming `per_page`

### Requirement: Operators
The operators SHALL be:

| Operator | Value | Matches |
|---|---|---|
| `is` | one value, or null | equal to it; null matches an empty field |
| `is_not` | one value, or null | not equal to it; null matches a set field |
| `is_any` | a list | equal to any of them |
| `is_none` | a list | equal to none of them, or empty |
| `is_all` | a list | a list field holding every one of them |
| `before`, `after` | a date or time | strictly before or after it |
| `before_inc`, `after_inc` | a date or time | before or after it, or on it |
| `on` | a date | within that day |

A date SHALL be `YYYY-MM-DD` and a time SHALL be RFC 3339 with an offset. A date compared with a stored time SHALL mean that whole local day: before a date is before the day starts, after a date is after the day ends, and `before_inc` and `after_inc` include the day. An empty field SHALL match none of the date operators. A list given to `is_any`, `is_none` or `is_all` SHALL NOT be empty.

#### Scenario: Due on or before
- **WHEN** issues are listed with `due_on` `before_inc` `2026-10-20`
- **THEN** issues due on or before that day are returned, and undated issues are not

#### Scenario: Closed today
- **WHEN** issues are listed with `closed_at` `on` today's date and every status
- **THEN** every issue closed since local midnight is returned

#### Scenario: Empty list value
- **WHEN** issues are listed with `status` `is_any` and an empty list
- **THEN** it is rejected as invalid

### Requirement: Enum selections
List filters on enum fields SHALL contain only distinct members of the field's declared enum and SHALL contain no more values than that enum has members. Boolean fields SHALL use the enum of JSON values `true` and `false`, so their list filters accept one or two distinct booleans. Strings and numbers SHALL NOT substitute for booleans. These rules apply to every list operator a field supports; text and id lists keep their existing limits.

#### Scenario: Both booleans
- **WHEN** issues are listed with `snoozed` `is_any` `[true,false]`
- **THEN** both snoozed and unsnoozed issues may match, subject to the other filters

#### Scenario: Repeated member
- **WHEN** a list filter selects `[false,false]` for a boolean field or `["open","open"]` for a status enum
- **THEN** it is rejected as invalid, naming the filter

#### Scenario: Too many enum values
- **WHEN** a list filter holds three values for a boolean field
- **THEN** it is rejected as invalid, naming the filter and the maximum of two values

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

### Requirement: Default filters
A list's default filters SHALL be part of its definition. Each default SHALL apply only when the view has no filter on that field; any filter on the field, with any operator, SHALL replace the default.

#### Scenario: Replacing a default
- **WHEN** issues are listed with `status` `is_any` `done` and `dropped`
- **THEN** closed issues are returned and the default of open, doing and waiting does not apply

### Requirement: Sorting
A list SHALL have a default sort used when the view has none. A sort SHALL place records with an empty sort field last in either direction, and SHALL break ties by id in the sort's direction, so the order is the same on every read of unchanged data.

#### Scenario: Due date descending
- **WHEN** issues due `2026-10-16`, `2026-10-20` and undated are listed sorted by `due_on` `desc`
- **THEN** they are returned due `2026-10-20`, then `2026-10-16`, then undated

### Requirement: Paging
`page` SHALL default to 1, with 0 meaning the same. `per_page` SHALL default to 30 when it is not given, so a list that grows does not come back whole unless asked for; `-1` SHALL mean every match on one page. A `per_page` of 0 or below `-1`, and a negative `page`, SHALL be rejected as invalid. A page past the last SHALL return no items and the same total, however large `page` and `per_page` are. A page SHALL hold every match it asks for, however many that is.

#### Scenario: Default page size
- **WHEN** 45 issues match and no `per_page` is given
- **THEN** the first 30 are returned, with total 45, `per_page` 30 and 2 pages

#### Scenario: Every match
- **WHEN** 45 issues match and `per_page` is `-1`
- **THEN** all 45 are returned, with 1 page

#### Scenario: Page size of 0
- **WHEN** a list is asked for with the JSON view `{"per_page":0}`
- **THEN** it is rejected as invalid, naming `per_page`

#### Scenario: Second page
- **WHEN** 45 issues match and page 2 is asked for with `per_page` 20
- **THEN** the 21st to 40th issues in sort order are returned, with total 45 and 3 pages

#### Scenario: Past the end
- **WHEN** 45 issues match and page 4 is asked for with `per_page` 20
- **THEN** no issues are returned, with total 45 and 3 pages

#### Scenario: Page too far to count
- **WHEN** 3 issues match and page 9223372036854775807 is asked for with `per_page` 2
- **THEN** no issues are returned, with total 3 and 2 pages

#### Scenario: Large page
- **WHEN** 40,000 issues match and `per_page` is `-1`
- **THEN** all 40,000 are returned with their labels and blockers

### Requirement: Page result
A list SHALL return its items together with the total number of records the view matched, the page, `per_page`, the number of pages, and the view as applied: with its defaults filled in as filters, its default sort if it had none, and its page. The number of pages SHALL be 1 or more when anything matched, for any `per_page`, and 0 when nothing did; with `per_page` `-1` it SHALL be 1 when anything matched.

#### Scenario: Defaults shown
- **WHEN** issues are listed with an empty view
- **THEN** the returned view holds the filters `status` `is_any` `open`, `doing` and `waiting`, `snoozed` `is` false and `deleted` `is` false, and the sort `priority` `asc`

#### Scenario: Huge per_page
- **WHEN** 3 issues match and `per_page` is 9223372036854775807
- **THEN** all 3 are returned, with 1 page

### Requirement: View limits
A view SHALL hold at most 100 filters, at most 500 values in one list filter, and at most 5,000 values across all its filters. The filter and value counts SHALL leave out one copy of each filter the list would add by default for that view, so the view a list returns as applied can always be passed back; a further copy SHALL count like any other filter. A search SHALL be at most 500 characters and SHALL NOT hold a NUL character. A view over a limit SHALL be rejected as invalid, naming the key at fault, and a view within the limits SHALL run.

#### Scenario: Too many filters
- **WHEN** issues are listed with 101 filters
- **THEN** it is rejected as invalid, naming `filters`

#### Scenario: Too many values
- **WHEN** issues are listed with `project_id` `is_any` 501 ids
- **THEN** it is rejected as invalid, naming that filter

#### Scenario: Search too long
- **WHEN** issues are listed with a search of 501 characters
- **THEN** it is rejected as invalid, naming `search`

#### Scenario: NUL in a search
- **WHEN** issues are listed with a search holding a NUL character
- **THEN** it is rejected as invalid, naming `search`

#### Scenario: At the limits
- **WHEN** issues are listed with 100 filters, one of them `labels` `is_all` 500 labels, and a search of 500 characters
- **THEN** the list runs and returns the matching issues

#### Scenario: Applied view at the limits passed back
- **WHEN** issues are listed with 100 `status` filters, and the view the list returns, holding the `snoozed` and `deleted` defaults as well, is listed again
- **THEN** the second list runs and returns the same issues

#### Scenario: Copies of a default filter
- **WHEN** issues are listed with 100 `status` filters and two copies of `deleted` `is` false
- **THEN** it is rejected as invalid, naming `filters`
