## MODIFIED Requirements

### Requirement: Reading history
History SHALL be read through a view (see `list-query`) with the fields `issue_id` (`is`, an issue id), `project_id` (`is`, a project id) and `at` (`before`, `after`, `before_inc`, `after_inc`, `on`, a date or time). A view with `search` SHALL be rejected as invalid. History SHALL be sortable by `at` only, default `asc`, oldest first; changesets at the same second SHALL keep the order they were written in. Paging SHALL count changesets, not changes.

Each changeset returned SHALL carry only the changes that match what was asked for: for an issue, the changes concerning it, including those of its comments, labels and links; for a project, the project's own changes. History SHALL be readable for a deleted issue or project. Reading the history of an issue or project that does not exist SHALL fail with a not-found error.

#### Scenario: One timeline
- **WHEN** issue 4 is added, labelled `review`, commented on and set to `done`
- **THEN** its history returns four changesets whose changes are `issue_created`, `label_added`, `comment_added` and `issue_updated`, in that order

#### Scenario: Only the asked-for record
- **WHEN** issue 4 with sub-issue 5 is deleted and issue 5's history is read
- **THEN** the delete's changeset is returned holding only the change for issue 5

#### Scenario: Since a time
- **WHEN** history is read with `at` `after_inc` 09:00 today
- **THEN** every changeset at or after 09:00 is returned with all its changes, oldest first

#### Scenario: Latest first, one page
- **WHEN** issue 4 has 30 changesets and its history is read sorted by `at` `desc` with `per_page` 10
- **THEN** its 10 most recent changesets are returned, newest first, with total 30 and 3 pages

#### Scenario: Search rejected
- **WHEN** history is read with the search `rebase`
- **THEN** it is rejected as invalid
