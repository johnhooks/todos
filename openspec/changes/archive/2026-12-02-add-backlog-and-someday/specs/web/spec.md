## MODIFIED Requirements

### Requirement: Serving the pages
`todos serve` SHALL serve the pages on the address it serves the HTTP API, behind the local request protection `http-api` describes. Every path not under `/api/`, and other than `/healthz` and `/mcp`, SHALL belong to the pages. A page SHALL answer as HTML with the content type `text/html; charset=utf-8`, and with a Content-Security-Policy that allows only a stylesheet from the server itself and permits form submissions only to the server itself, forbids scripts and forbids the page being framed; an experiment's page SHALL also allow inline styles, and nothing more. A page SHALL load nothing from another address. `GET /` SHALL redirect to `/today`.

#### Scenario: Root goes to Today
- **WHEN** `GET /` is requested
- **THEN** the response is status 302 with `Location` `/today`

#### Scenario: Nothing from elsewhere
- **WHEN** `GET /today` is requested
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, and its Content-Security-Policy allows a stylesheet from the server, permits same-origin forms, forbids scripts and framing, and allows no other resource loads

## ADDED Requirements

### Requirement: Work-list navigation
Today, Backlog and Someday SHALL have shared, keyboard-accessible navigation to `/today`, `/backlog` and `/someday`, identifying the current page. Root SHALL continue to redirect to Today. Navigation SHALL NOT change records. The Today list's selection and grouping SHALL remain unchanged.

#### Scenario: Navigate the lists
- **WHEN** any of the three work-list pages is opened
- **THEN** all three destinations are available as links and the current destination is identified

### Requirement: Backlog page
`GET /backlog` SHALL show live open issues that are not snoozed and not picked for Today, in the store's default order. Blocked issues SHALL remain eligible and show their blockers. Waiting, doing, someday, done, dropped and deleted issues SHALL be excluded. Due dates SHALL NOT by themselves add an item to Today or remove it from Backlog. The page SHALL show the matching total and the current page of issues, with an empty state when none match.

Rows SHALL show the same applicable issue details, external links and expandable plain-text notes as Today. They SHALL have no mutation controls. The page SHALL NOT introduce a backlog status or change an issue merely by reading it.

#### Scenario: Backlog membership
- **WHEN** open unpicked, open picked, snoozed open, waiting, doing, someday, closed and deleted issues exist
- **THEN** Backlog includes only live unsnoozed unpicked open issues

#### Scenario: Blocked work remains in Backlog
- **WHEN** an otherwise eligible open issue is blocked by a someday issue
- **THEN** Backlog shows it with that blocker identified

### Requirement: Someday page
`GET /someday` SHALL show live issues whose status is someday, in the store's default order, with the matching total and current page. It SHALL use the same row details, links, notes and empty-state behavior as Backlog. Each row SHALL additionally identify its direct live `blocks` targets by ID and title, including targets outside the current page or filters. Deleted targets SHALL be omitted. These are relationship details, not a list of issues selected for movement. Reading the page SHALL NOT change dependent issues or offer bulk movement or confirmation controls.

#### Scenario: Possibilities with consequences
- **WHEN** someday issue 4 blocks open issue 7, someday issue 8 and deleted issue 9
- **THEN** the Someday row for 4 shows that it blocks 7 and 8, with their titles, and omits 9

#### Scenario: No possibilities
- **WHEN** no live someday issues match
- **THEN** the page shows zero matching issues and an empty-state message

### Requirement: Filtering and paging work lists
Backlog and Someday SHALL accept `q`, `project`, `person` and `page` query parameters. Search SHALL match title and notes using the store's search rules. Project and person filters SHALL use positive numeric IDs; person SHALL match owed-to or waiting-on relationships. Empty search or selector values SHALL mean no filter. Missing page SHALL mean 1. Each page SHALL contain at most 30 issues. Filters SHALL combine with AND and SHALL never replace the page's fixed status, deletion, snooze or Today constraints. An issue without a project or people SHALL remain visible when those filters are unset.

The page SHALL provide a labelled search input and project/person selectors with an all-values option. Options SHALL include every nondeleted project and person, without silently truncating at the service's default page size; a selected existing deleted entity SHALL remain identified as deleted so retained associations can be filtered. A well-formed ID that does not exist SHALL produce an empty result and a visible selected-ID label rather than silently dropping the filter.

Filtering SHALL use GET and work without JavaScript. Submitted controls and paging links SHALL preserve active filters; submitting changed filters SHALL reset to page 1. Paging SHALL expose previous/next navigation where applicable and the matching total. A page beyond the last SHALL return an empty page with a way back to page 1. Unknown or repeated parameters, malformed IDs, invalid page values, paging overflow and invalid search input SHALL return status 400 with an HTML explanation naming the input. User-provided values SHALL be escaped as text. Non-GET mutation requests SHALL retain the existing method-not-allowed behavior. Reads SHALL record no mutation history.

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

### Requirement: Work-list design examples
The design page SHALL show the actual navigation, filter controls, paging controls, Backlog and Someday panels using made-up data, including empty, filtered, paged and blocking-dependency states. They SHALL follow the existing design system in light and dark, work at narrow widths, preserve keyboard focus visibility, and read or write no real records. New parts SHALL first be tried in an experiment before adoption.

#### Scenario: Review the new work-list parts
- **WHEN** the design page is opened in light or dark at desktop or narrow width
- **THEN** the new controls and panels are visible using the same parts as the real pages, with readable labels and keyboard focus
