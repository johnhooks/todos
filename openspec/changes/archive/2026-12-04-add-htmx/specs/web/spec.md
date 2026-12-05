## MODIFIED Requirements

### Requirement: Filtering and paging work lists
Backlog and Someday SHALL accept `q`, `project`, `person` and `page` query parameters. Search SHALL match title and notes using the store's search rules. Project and person filters SHALL use positive numeric IDs; person SHALL match owed-to or waiting-on relationships. Empty search or selector values SHALL mean no filter. Missing page SHALL mean 1. Each page SHALL contain at most 30 issues. Filters SHALL combine with AND and SHALL never replace the page's fixed status, deletion, snooze or Today constraints. An issue without a project or people SHALL remain visible when those filters are unset.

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

## ADDED Requirements

### Requirement: Page scripts
A page that draws issues SHALL load exactly two scripts, `/assets/htmx.min.js` and `/assets/copy.js`, both from the server itself, and no other. The htmx script SHALL be the release the server records as pinned, byte for byte, with its version, SHA-256 and licence recorded beside it. Such a page SHALL carry a `htmx-config` meta tag whose JSON turns off `eval`, scripts in swapped content, the inline indicator styles, the history cache, scrolling on a boosted swap and sending a history restore as an htmx request, restricts requests to the server itself, and has a response of status 4xx or 5xx swapped like any other, so an error section is shown. Only an element that opts in with `hx-boost` SHALL be handled by htmx; links, filter forms and every other form SHALL behave as without it. A page that draws no issues, and every experiment, SHALL load neither script.

#### Scenario: Scripts on a page with rows
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested
- **THEN** each loads `/assets/htmx.min.js` and `/assets/copy.js` and no other script, and carries a `htmx-config` whose JSON sets `allowEval`, `allowScriptTags`, `includeIndicatorStyles`, `scrollIntoViewOnBoost` and `historyRestoreAsHxRequest` to false, `historyCacheSize` to 0 and `selfRequestsOnly` to true, and has 4xx and 5xx responses swapped

#### Scenario: The pinned release
- **WHEN** `/assets/htmx.min.js` is requested
- **THEN** it is served as JavaScript and its SHA-256 equals the pinned release's recorded SHA-256

#### Scenario: Pages without rows
- **WHEN** the error page and an experiment are requested
- **THEN** neither loads a script

#### Scenario: Only opt-in forms
- **WHEN** a work page is requested
- **THEN** the only elements carrying an `hx-` attribute are the pick and unpick forms

### Requirement: List fragments
A request with the header `HX-Request: true` to `GET /today`, `GET /backlog` or `GET /someday` SHALL be answered, with the status and content type the full page has, with only the list panel: the one `section` that holds the page's bar, its filters, its rows and its paging, exactly as the full page contains it, with no document, head, menu or layout around it. The same request without the header SHALL be answered with the full page. An error answered to a request with that header, whatever page route it was made to, SHALL be the error section alone with the status the full error page has. Every page answer SHALL carry `Vary: HX-Request`. A fragment SHALL carry the same Content-Security-Policy as a page, and reading one SHALL record no history.

#### Scenario: Panel only
- **WHEN** `GET /backlog?q=review` is requested with `HX-Request: true`
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, begins with the work-list section, holds no `<html`, `<head` or menu, and appears verbatim inside the full page answer to the same request without the header

#### Scenario: Each list
- **WHEN** `/today`, `/backlog` and `/someday` are requested with `HX-Request: true`
- **THEN** each answers its own panel, and a row's pick or unpick form in it posts with a `next` naming that request's path and query

#### Scenario: Errors are sections
- **WHEN** a pick of a doing issue's unpick, an unknown issue's pick and a malformed id are posted with `HX-Request: true`
- **THEN** each answers its page's status with the problem section alone, and without the header answers the full error page

#### Scenario: Cached apart
- **WHEN** any page route is requested, with and without `HX-Request`
- **THEN** both answers carry `Vary: HX-Request`
