## MODIFIED Requirements

### Requirement: Work-list navigation
Today, Backlog, Someday and Issues SHALL have shared, keyboard-accessible navigation to `/today`, `/backlog`, `/someday` and `/issues`, identifying the current page. Root SHALL continue to redirect to Today. Navigation SHALL NOT change records. The Today list's selection and grouping SHALL remain unchanged.

#### Scenario: Navigate the lists
- **WHEN** any of the four work-list pages is opened
- **THEN** all four destinations are available as links and the current destination is identified

### Requirement: Filtering and paging work lists
Backlog, Someday and Issues SHALL accept `q`, `project`, `person` and `page` query parameters. Search SHALL match title and notes using the store's search rules. Project and person filters SHALL use positive numeric IDs; person SHALL match owed-to or waiting-on relationships. Empty search or selector values SHALL mean no filter. Missing page SHALL mean 1. Each page SHALL contain at most 30 issues. Filters SHALL combine with AND and SHALL never replace the view's locked or default filters that `views` describes. An issue without a project or people SHALL remain visible when those filters are unset.

The page SHALL provide a labelled search input and project/person selectors with an all-values option. Options SHALL include every nondeleted project and person, without silently truncating at the service's default page size; a selected existing deleted entity SHALL remain identified as deleted so retained associations can be filtered. A well-formed ID that does not exist SHALL produce an empty result and a visible selected-ID label rather than silently dropping the filter.

Filtering SHALL use GET and work without JavaScript. Submitted controls and paging links SHALL preserve active filters; submitting changed filters SHALL reset to page 1. Paging SHALL expose previous/next navigation where applicable and the matching total. A page beyond the last SHALL redirect, with status 302, to the last valid page, which is page 1 when nothing matches, keeping every filter. Unknown or repeated parameters, malformed IDs, invalid page values, paging overflow and invalid search input SHALL return status 400 with an HTML explanation naming the input. User-provided values SHALL be escaped as text. Non-GET requests to a page route SHALL retain the existing method-not-allowed behavior, except the POST routes `pick-actions` describes. Reads SHALL record no mutation history.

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
- **WHEN** a valid unknown entity ID is selected
- **THEN** the page returns status 200 with no matching rows, retains the selection and offers a clear way to reset filters or return to page 1

#### Scenario: Page beyond the last
- **WHEN** 35 someday issues match a search and `/someday?q=maybe&page=99` is requested
- **THEN** the response is status 302 with `Location` `/someday?page=2&q=maybe`, which shows the remaining 5 with the search kept

#### Scenario: Page past an empty list
- **WHEN** nothing matches and `/backlog?page=3` is requested
- **THEN** the response is status 302 with `Location` `/backlog?page=1`, which shows the empty state

### Requirement: Application shell
Successful Today, Backlog, Someday and Issues pages SHALL share an application shell comprising application identity, work-list navigation and the selected view's content. On desktop, navigation SHALL occupy a left menu and the issue list SHALL occupy the main area beside it. Each page SHALL identify the selected view with a visible heading and retain its existing counts and controls within that view. The shell SHALL provide one main content landmark and a keyboard-accessible skip link to it.

The menu SHALL follow the design system's Ableton Live look: a header bar carrying the application name whose height matches a view's header bar, a section label reading "Views", and compact, flat destination rows without boxes or separators, the current destination distinguished by weight and the view colour. The section label MAY be hidden when the menu reflows above the content.

The menu SHALL offer Today, Backlog, Someday and Issues, in that order, as ordinary links to their routes, with exactly one current destination identified, including when the URL has filters or a page number. The menu SHALL NOT display unimplemented destinations, capture or mutation controls, or counts requiring additional queries. Switching destinations SHALL open that destination's base URL; query state SHALL remain in the URL and browser history rather than being remembered independently by the shell.

#### Scenario: Desktop shell
- **WHEN** any work-list page is opened at a desktop width
- **THEN** the left menu and main issue list appear beside each other, with the view heading, count and applicable controls in the main area

#### Scenario: Menu in the design language
- **WHEN** any work-list page is opened at a desktop width in light or dark
- **THEN** the menu's header bar lines up with the view's header bar, destinations are dense flat rows, and the current destination is bold on the view colour, using only existing colour and size roles

#### Scenario: Navigate from a filtered list
- **WHEN** a filtered page of Someday is displayed and Backlog is selected in the menu
- **THEN** Someday is identified as current before navigation, the link opens `/backlog` without carrying Someday's filters, and Backlog is identified as current afterward

#### Scenario: Skip repeated navigation
- **WHEN** the page is navigated by keyboard
- **THEN** a visible-on-focus skip link lets the user move directly to the single main content region, and navigation links retain visible focus

### Requirement: Shell layout and reflow
The shell SHALL own the work pages' outer geometry. At the same viewport width, Today, Backlog, Someday and Issues SHALL use the same menu width, main-area boundaries and content inset regardless of the selected view, empty results or the presence of a vertical scrollbar. The issue list SHALL fill the main area's available width instead of independently centering a fixed-width panel within it.

At narrow widths, the left menu SHALL reflow above the content into compact, labelled navigation with all four destinations available. Navigation SHALL NOT depend on hover, an icon-only rail, JavaScript, or a stored preference. At 360 CSS pixels wide, long titles, dependency details, notes, selectors and paging controls SHALL wrap without horizontal page scrolling or obscured controls. Pages SHALL use normal document scrolling, without a separately scrolling issue-list pane, and retain the existing light/dark palette and contrast requirements.

#### Scenario: Stable list geometry
- **WHEN** the same desktop viewport displays a short Today list, an empty Backlog and a Someday page long enough to scroll
- **THEN** the menu and main-area boundaries remain consistent and the rows fill the main area

#### Scenario: Narrow shell
- **WHEN** a work-list page is opened at 360 CSS pixels wide
- **THEN** labelled navigation appears above the list, all destinations and list controls remain usable by keyboard, and the page has no horizontal overflow

### Requirement: Shell preserves issue-list behavior
The shell SHALL present the existing lists without changing their membership, sorting, queries or mutations. Today SHALL remain unpaged with Doing and Next grouping. Backlog and Someday SHALL retain their fixed membership, GET filters, selections, 30-row paging, error handling and empty states, and Issues SHALL behave as `views` describes. Issue rows SHALL retain priority badges, details, external links and expandable plain-text notes; Someday SHALL retain its direct live blocks targets. There SHALL be no new issue-selection state or detail pane.

The shell SHALL add no database reads or writes of its own. Routes, page titles, root redirect, request protection and content security policy SHALL remain compatible. Design pages and generic error pages SHALL remain usable standalone; embedding shell examples SHALL NOT introduce nested main landmarks.

#### Scenario: Existing lists inside the shell
- **WHEN** Today, Backlog, Someday or Issues is displayed inside the shell
- **THEN** the list's existing rows, grouping, details, filters and paging remain available and no mutation history is recorded

#### Scenario: Standalone utility pages
- **WHEN** the design catalogue, an experiment or a generic error page is opened
- **THEN** it retains its standalone document structure without nested main landmarks or menu data queries

### Requirement: List fragments
A request with the header `HX-Request: true` to `GET /today`, `GET /backlog`, `GET /someday` or `GET /issues` SHALL be answered, with the status and content type the full page has, with only the list panel: the one `section` that holds the page's bar, its filters, its rows and its paging, as the full page contains it but for the `autofocus` attribute and followed by the status update `htmx-extension` describes, with no document, head, menu or layout around it. The same request without the header SHALL be answered with the full page. An error answered to a request with that header, whatever page route it was made to, SHALL be the error section, with `autofocus` and its status update, and nothing else, with the status the full error page has. Every page answer SHALL carry `Vary: HX-Request`. A fragment SHALL carry the same Content-Security-Policy as a page, and reading one SHALL record no history.

#### Scenario: Panel only
- **WHEN** `GET /backlog?q=review` is requested with `HX-Request: true`
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, begins with the work-list section, holds no `<html`, `<head` or menu, and, once its `autofocus` attribute and the status update that follows are removed, appears verbatim inside the full page answer to the same request without the header

#### Scenario: Each list
- **WHEN** `/today`, `/backlog`, `/someday` and `/issues` are requested with `HX-Request: true`
- **THEN** each answers its own panel, and a row's pick or unpick form in it posts with a `next` naming that request's path and query

#### Scenario: Errors are sections
- **WHEN** a pick of a doing issue's unpick, an unknown issue's pick and a malformed id are posted with `HX-Request: true`
- **THEN** each answers its page's status with the problem section and its status update alone, and without the header answers the full error page

#### Scenario: Cached apart
- **WHEN** any page route is requested, with and without `HX-Request`
- **THEN** both answers carry `Vary: HX-Request`
