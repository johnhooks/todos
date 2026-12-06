# issue-page Specification

## Purpose

A page of its own for one issue, at an address that names it, so a single issue can be shared, bookmarked and opened without script, apart from any view's list.

## Requirements

### Requirement: The issue page
`GET /issues/{id}` SHALL answer, for a live issue, a page in the application shell, titled by the issue's title, with no view marked current in the menu, holding the issue whole, laid out as a view is. A header bar SHALL come first, a trail to the issue: Issues (a link to Issues), the issue's project when it has one (a link to Issues filtered by it), and the issue's id and title, marked as the current page; it SHALL hold no actions, which are the properties panel's alone. Under it, a main column SHALL hold the issue's title as the page's heading, its notes in full keeping their line breaks as the body under it or that it has none, its links under the notes, a web address opening in a new tab and a file as text, or that it has none, its sub-issues with how many of them are closed or that it has none, and its comments, oldest first, each with when it was written, or that it has none. Beside the main column on the right SHALL be the properties panel `issue-panel` describes, drawn by the same part as beside a list, its menus and actions included, without its links, which the main column holds, the id and title the header and main column already show, its Close, the header's toggle, its Open link or its line about notes and comments. Below the width at which both fit, the header, the properties panel and the main column SHALL stand one above the other in that order, at the full width. An issue that does not exist, or is deleted, SHALL answer the pages' 404; a malformed id SHALL answer status 400 naming the id, as the context route does. Text from the store SHALL be set as text, and reading the page SHALL record no history or preference. At 360 CSS pixels wide nothing on the page SHALL scroll it sideways.

#### Scenario: Everything on its page
- **WHEN** issue 7 has a project, a link, notes, sub-issues and a comment, and `/issues/7` is requested
- **THEN** the page answers status 200 titled by issue 7's title; its header's trail reads Issues, the project and issue 7 with its title, and holds no actions; its main column's heading is the title, over the notes, then the link, the sub-issues and the comment; and the properties panel beside it shows the project and the actions, and not the link

#### Scenario: Unknown or deleted issue
- **WHEN** `/issues/999` is requested and no issue 999 exists, and a deleted issue's page is requested
- **THEN** each answers the pages' 404

#### Scenario: Malformed id
- **WHEN** `/issues/abc` is requested
- **THEN** it answers status 400 naming the id

#### Scenario: A phone
- **WHEN** an issue's page is opened at 360 CSS pixels wide
- **THEN** its header, its properties panel and its main column stand one above the other at the full width, and nothing scrolls the page sideways

### Requirement: Actions on the issue page
The issue page's properties panel SHALL offer the actions the panel beside a list offers, the priority menu, the status menu with its confirm for done and dropped, pick or unpick, and copy context, each returning to the issue page: its `next` SHALL be the page's address, and with script the answer SHALL replace the page's issue in place, taking focus and announced, as an action on a list replaces the list. Its parent, its sub-issues in the main column and its relations SHALL link to their issue pages.

#### Scenario: Picked from its page
- **WHEN** open unpicked issue 7's page offers pick and it is chosen
- **THEN** issue 7 is picked, the browser returns to `/issues/7`, and the page offers unpick

#### Scenario: Done from its page
- **WHEN** Done is confirmed from issue 7's page
- **THEN** issue 7 is done and the browser returns to `/issues/7`, which shows it done

### Requirement: Reaching the issue page
A row's title on every view SHALL link to its issue page and open it in one click, with or without script; a click that asks for a new tab or window SHALL open it there, as any link does. Each row SHALL also hold, after its status and before its title, a preview, a small eye icon named "Preview issue {id}", which shows the issue in the side panel as `issue-panel` describes, and which, as a link to the issue page, opens it in a new tab for such a click too. The issue panel SHALL hold an Open link to the page. A row's id SHALL take a column four digits wide, its digits one width, so the status, the preview and the title line up across rows whose ids have up to four digits.

#### Scenario: Without script
- **WHEN** a row's title is followed in a browser that runs no scripts
- **THEN** the browser loads that issue's page

#### Scenario: Open from a row
- **WHEN** `/backlog` is requested and issue 7's title is followed in a browser that runs scripts
- **THEN** the row holds priority, id, status, then a preview named "Preview issue 7", then the title linking to `/issues/7`, and following the title loads issue 7's page

#### Scenario: A new tab from a preview
- **WHEN** issue 7's preview is clicked with the modifier key for a new tab in a browser that runs scripts
- **THEN** issue 7's page opens in a new tab, and the list's panel does not change
