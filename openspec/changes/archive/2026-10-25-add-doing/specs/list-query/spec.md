## MODIFIED Requirements

### Requirement: Default filters
A list's default filters SHALL be part of its definition. Each default SHALL apply only when the view has no filter on that field; any filter on the field, with any operator, SHALL replace the default.

#### Scenario: Replacing a default
- **WHEN** issues are listed with `status` `is_any` `done` and `dropped`
- **THEN** closed issues are returned and the default of open, doing and waiting does not apply

### Requirement: Page result
A list SHALL return its items together with the total number of records the view matched, the page, `per_page`, the number of pages, and the view as applied: with its defaults filled in as filters, its default sort if it had none, and its page. The number of pages SHALL be 1 or more when anything matched, for any `per_page`, and 0 when nothing did; with `per_page` `-1` it SHALL be 1 when anything matched.

#### Scenario: Defaults shown
- **WHEN** issues are listed with an empty view
- **THEN** the returned view holds the filters `status` `is_any` `open`, `doing` and `waiting`, `snoozed` `is` false and `deleted` `is` false, and the sort `priority` `asc`

#### Scenario: Huge per_page
- **WHEN** 3 issues match and `per_page` is 9223372036854775807
- **THEN** all 3 are returned, with 1 page
