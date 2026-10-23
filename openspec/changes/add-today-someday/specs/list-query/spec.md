## MODIFIED Requirements

### Requirement: Page result
A list SHALL return its items together with the total number of records the view matched, the page, `per_page`, the number of pages, and the view as applied: with its defaults filled in as filters, its default sort if it had none, and its page. The number of pages SHALL be 1 or more when anything matched, for any `per_page`, and 0 when nothing did; with `per_page` `-1` it SHALL be 1 when anything matched.

#### Scenario: Defaults shown
- **WHEN** issues are listed with an empty view
- **THEN** the returned view holds the filters `status` `is_any` `open` and `waiting`, `snoozed` `is` false, `someday` `is` false and `deleted` `is` false, and the sort `priority` `asc`

#### Scenario: Huge per_page
- **WHEN** 3 issues match and `per_page` is 9223372036854775807
- **THEN** all 3 are returned, with 1 page
