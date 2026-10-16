## MODIFIED Requirements

### Requirement: View limits
A view SHALL hold at most 100 filters, at most 500 values in one list filter, and at most 5,000 values across all its filters. The filter and value counts SHALL leave out one copy of each filter the list would add by default for that view, so the view a list returns as applied can always be passed back; a further copy SHALL count like any other filter. A search SHALL be at most 500 characters and SHALL NOT hold a NUL character. A view over a limit SHALL be rejected as invalid, naming the key at fault, and a view within the limits SHALL run.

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

#### Scenario: Applied view at the limits passed back
- **WHEN** issues are listed with 100 `status` filters, and the view the list returns, holding the `snoozed` and `deleted` defaults as well, is listed again
- **THEN** the second list runs and returns the same issues

#### Scenario: Copies of a default filter
- **WHEN** issues are listed with 100 `status` filters and two copies of `deleted` `is` false
- **THEN** it is rejected as invalid, naming `filters`
