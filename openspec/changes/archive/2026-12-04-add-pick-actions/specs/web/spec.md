## MODIFIED Requirements

### Requirement: Backlog page
`GET /backlog` SHALL show live open issues that are not snoozed and not picked for Today, in the store's default order. Blocked issues SHALL remain eligible and show their blockers. Waiting, doing, someday, done, dropped and deleted issues SHALL be excluded. Due dates SHALL NOT by themselves add an item to Today or remove it from Backlog. The page SHALL show the matching total and the current page of issues, with an empty state when none match.

Rows SHALL show the same applicable issue details, external links and expandable plain-text notes as Today. Each row SHALL carry the pick action `pick-actions` describes and no other mutation control. The page SHALL NOT introduce a backlog status or change an issue merely by reading it.

#### Scenario: Backlog membership
- **WHEN** open unpicked, open picked, snoozed open, waiting, doing, someday, closed and deleted issues exist
- **THEN** Backlog includes only live unsnoozed unpicked open issues

#### Scenario: Blocked work remains in Backlog
- **WHEN** an otherwise eligible open issue is blocked by a someday issue
- **THEN** Backlog shows it with that blocker identified

### Requirement: Filtering and paging work lists
Backlog and Someday SHALL accept `q`, `project`, `person` and `page` query parameters. Search SHALL match title and notes using the store's search rules. Project and person filters SHALL use positive numeric IDs; person SHALL match owed-to or waiting-on relationships. Empty search or selector values SHALL mean no filter. Missing page SHALL mean 1. Each page SHALL contain at most 30 issues. Filters SHALL combine with AND and SHALL never replace the page's fixed status, deletion, snooze or Today constraints. An issue without a project or people SHALL remain visible when those filters are unset.

The page SHALL provide a labelled search input and project/person selectors with an all-values option. Options SHALL include every nondeleted project and person, without silently truncating at the service's default page size; a selected existing deleted entity SHALL remain identified as deleted so retained associations can be filtered. A well-formed ID that does not exist SHALL produce an empty result and a visible selected-ID label rather than silently dropping the filter.

Filtering SHALL use GET and work without JavaScript. Submitted controls and paging links SHALL preserve active filters; submitting changed filters SHALL reset to page 1. Paging SHALL expose previous/next navigation where applicable and the matching total. A page beyond the last SHALL return an empty page with a way back to page 1. Unknown or repeated parameters, malformed IDs, invalid page values, paging overflow and invalid search input SHALL return status 400 with an HTML explanation naming the input. User-provided values SHALL be escaped as text. Non-GET requests to a page route SHALL retain the existing method-not-allowed behavior, except the POST routes `pick-actions` describes. Reads SHALL record no mutation history.

#### Scenario: Combined filters
- **WHEN** `/backlog?q=review&project=2&person=3` is opened
- **THEN** only backlog issues matching all three filters appear and the controls retain those selections

#### Scenario: Paging keeps the selection
- **WHEN** 35 someday issues match a search and the next-page link is followed
- **THEN** page 2 shows the remaining 5, retains the search and offers a previous-page link

#### Scenario: Invalid filter
- **WHEN** a work-list page receives a repeated parameter, unknown parameter, malformed ID, page 0, an overflowing page, or search text rejected by the store
- **THEN** it returns HTML status 400 naming the invalid input and changes no records

#### Scenario: Selector options beyond the default page
- **WHEN** more than 30 people or projects exist
- **THEN** the selectors include those beyond the first service page

#### Scenario: Missing selection and empty page
- **WHEN** a valid unknown entity ID is selected or a valid page beyond the last is requested
- **THEN** the page returns status 200 with no matching rows, retains the selection and offers a clear way to reset filters or return to page 1

### Requirement: Issue actions and copy context
Every issue on the Today, Backlog and Someday pages and on the design page's issue example SHALL end with an actions area, which holds copy context, a link to that issue's `/issues/{id}/context`, and, where `pick-actions` says they apply, pick and unpick. An action SHALL be an icon with no visible label in a flat button with a thin outline and the row's own background, SHALL carry an accessible name and a title ("Copy context" for this one), SHALL be visible without hover, reachable and activated by keyboard, have a touch area at least 24 CSS pixels square, and SHALL follow the light and dark palettes with enough contrast against the row. With script, activating copy context SHALL write the text that address serves to the clipboard, without leaving the page, show a check in place of the icon for a moment and announce "Copied" to assistive technology; when the text cannot be fetched or written, it SHALL do nothing but follow the link, so the text is shown. Without script it SHALL be that link.

#### Scenario: Actions on every issue
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested with issues on each
- **THEN** every issue ends with an actions area holding a link named "Copy context" whose address is `/issues/{id}/context` for that issue, with no visible text label, and each page loads the copy script from `/assets/copy.js`

#### Scenario: Works without script
- **WHEN** the copy-context action is followed in a browser that runs no script
- **THEN** the browser shows the issue's context text

#### Scenario: Copying
- **WHEN** the copy-context action is activated in a browser that runs scripts
- **THEN** the clipboard holds exactly the text `/issues/{id}/context` serves, the page has not navigated, the icon shows a check until it reverts, and "Copied" is announced
