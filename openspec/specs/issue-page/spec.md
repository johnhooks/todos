# issue-page Specification

## Purpose

A page of its own for one issue, at an address that names it, so a single issue can be shared, bookmarked and opened without script, apart from any view's list.

## Requirements

### Requirement: The issue page
`GET /issues/{id}` SHALL answer, for a live issue, a page in the application shell, titled by the issue's title, with no view marked current in the menu, holding the issue whole: everything `issue-panel` says its panel holds, in the same order, as the page's main content, with the issue's title as the page's heading and without the panel's Close or the header's toggle. An issue that does not exist, or is deleted, SHALL answer the pages' 404; a malformed id SHALL answer status 400 naming the id, as the context route does. Text from the store SHALL be set as text, and reading the page SHALL record no history or preference. At 360 CSS pixels wide nothing on the page SHALL scroll it sideways.

#### Scenario: Everything on its page
- **WHEN** issue 7 has a project, a link, notes, sub-issues and a comment, and `/issues/7` is requested
- **THEN** the page answers status 200 titled by issue 7's title, its heading is that title, and it shows the project, the link, the notes, the sub-issues and the comment

#### Scenario: Unknown or deleted issue
- **WHEN** `/issues/999` is requested and no issue 999 exists, and a deleted issue's page is requested
- **THEN** each answers the pages' 404

#### Scenario: Malformed id
- **WHEN** `/issues/abc` is requested
- **THEN** it answers status 400 naming the id

### Requirement: Actions on the issue page
The issue page SHALL offer the actions its panel offers, the priority menu, the status menu with its confirm for done and dropped, pick or unpick, and copy context, each returning to the issue page: its `next` SHALL be the page's address, and with script the answer SHALL replace the page's issue in place, taking focus and announced, as an action on a list replaces the list. Its parent, sub-issues and relations SHALL link to their issue pages.

#### Scenario: Picked from its page
- **WHEN** open unpicked issue 7's page offers pick and it is chosen
- **THEN** issue 7 is picked, the browser returns to `/issues/7`, and the page offers unpick

#### Scenario: Done from its page
- **WHEN** Done is confirmed from issue 7's page
- **THEN** issue 7 is done and the browser returns to `/issues/7`, which shows it done

### Requirement: Reaching the issue page
A row's title on every view SHALL link to its issue page, and the issue panel SHALL hold an Open link to it, so that without script a title opens the page and with script the page is one step away.

#### Scenario: Without script
- **WHEN** a row's title is followed in a browser that runs no scripts
- **THEN** the browser loads that issue's page
