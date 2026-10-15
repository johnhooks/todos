# list-query Specification

## Purpose

A view describes which records a list returns, in what order and which page of them. One shape, borrowed from WordPress DataViews, serves the store, the command line and the MCP and web layers, so a filter written once means the same thing everywhere.

## Requirements

### Requirement: View shape
A list SHALL be asked for with a view holding: `search`, a string; `filters`, a list of filters each with a `field`, an `operator` and a `value`; `sort`, with a `field` and a `direction` of `asc` or `desc`; `page`, counted from 1; and `perPage`. Every part SHALL be optional. As JSON, a view SHALL use exactly these keys. Filters SHALL all apply together, including several filters on the same field.

#### Scenario: Two filters
- **WHEN** issues are listed with filters `status` `is` `waiting` and `priority` `is` `high`
- **THEN** only waiting issues of high priority are returned

#### Scenario: Empty view
- **WHEN** a list is asked for with no view parts set
- **THEN** it returns what that list returns by default, in its default order

### Requirement: Operators
The operators SHALL be:

| Operator | Value | Matches |
|---|---|---|
| `is` | one value, or null | equal to it; null matches an empty field |
| `isNot` | one value, or null | not equal to it; null matches a set field |
| `isAny` | a list | equal to any of them |
| `isNone` | a list | equal to none of them, or empty |
| `isAll` | a list | a list field holding every one of them |
| `before`, `after` | a date or time | strictly before or after it |
| `beforeInc`, `afterInc` | a date or time | before or after it, or on it |
| `on` | a date | within that day |

A date SHALL be `YYYY-MM-DD` and a time SHALL be RFC 3339 with an offset. A date compared with a stored time SHALL mean that whole local day: before a date is before the day starts, after a date is after the day ends, and `beforeInc` and `afterInc` include the day. An empty field SHALL match none of the date operators. A list given to `isAny`, `isNone` or `isAll` SHALL NOT be empty.

#### Scenario: Due on or before
- **WHEN** issues are listed with `due_on` `beforeInc` `2026-10-20`
- **THEN** issues due on or before that day are returned, and undated issues are not

#### Scenario: Closed today
- **WHEN** issues are listed with `closed_at` `on` today's date and every status
- **THEN** every issue closed since local midnight is returned

#### Scenario: Empty list value
- **WHEN** issues are listed with `status` `isAny` and an empty list
- **THEN** it is rejected as invalid

### Requirement: Fields are fixed
Each list SHALL define the fields it can filter and sort by, and for each field the operators it accepts and the type of its value. A filter on a field the list does not define, an operator the field does not accept, a value of the wrong type or outside the field's allowed values, and a sort on a field that cannot be sorted SHALL each be rejected as invalid, naming the filter by its position and the field at fault. Nothing in a view SHALL be ignored.

#### Scenario: Unknown field
- **WHEN** issues are listed with the filter `assignee` `is` `Sam`
- **THEN** it is rejected as invalid, naming the first filter and `assignee`, and no issues are returned

#### Scenario: Operator not allowed
- **WHEN** issues are listed with `status` `before` `2026-10-20`
- **THEN** it is rejected as invalid, naming `status` and `before`

#### Scenario: Value not allowed
- **WHEN** issues are listed with `priority` `is` `critical`
- **THEN** it is rejected as invalid, naming `priority`

#### Scenario: Unsortable field
- **WHEN** issues are listed sorted by `labels`
- **THEN** it is rejected as invalid, naming the sort

### Requirement: Default filters
A list's default filters SHALL be part of its definition. Each default SHALL apply only when the view has no filter on that field; any filter on the field, with any operator, SHALL replace the default.

#### Scenario: Replacing a default
- **WHEN** issues are listed with `status` `isAny` `done` and `dropped`
- **THEN** closed issues are returned and the default of open and waiting does not apply

### Requirement: Sorting
A list SHALL have a default sort used when the view has none. A sort SHALL place records with an empty sort field last in either direction, and SHALL break ties by id in the sort's direction, so the order is the same on every read of unchanged data.

#### Scenario: Due date descending
- **WHEN** issues due `2026-10-16`, `2026-10-20` and undated are listed sorted by `due_on` `desc`
- **THEN** they are returned due `2026-10-20`, then `2026-10-16`, then undated

### Requirement: Paging
`page` SHALL default to 1, with 0 meaning the same, and `perPage` to 0, which SHALL mean every match on one page. A negative `perPage` or `page` SHALL be rejected as invalid. A page past the last SHALL return no items and the same total.

#### Scenario: Second page
- **WHEN** 45 issues match and page 2 is asked for with `perPage` 20
- **THEN** the 21st to 40th issues in sort order are returned, with total 45 and 3 pages

#### Scenario: Past the end
- **WHEN** 45 issues match and page 4 is asked for with `perPage` 20
- **THEN** no issues are returned, with total 45 and 3 pages

### Requirement: Page result
A list SHALL return its items together with the total number of records the view matched, the page, `perPage`, the number of pages, and the view as applied: with its defaults filled in as filters, its default sort if it had none, and its page. With `perPage` 0 the number of pages SHALL be 1 when anything matched and 0 when nothing did.

#### Scenario: Defaults shown
- **WHEN** issues are listed with an empty view
- **THEN** the returned view holds the filters `status` `isAny` `open` and `waiting`, `snoozed` `is` false and `deleted` `is` false, and the sort `priority` `asc`
