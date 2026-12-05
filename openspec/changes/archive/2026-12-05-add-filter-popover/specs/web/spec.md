## MODIFIED Requirements

### Requirement: Filtering and paging work lists
Today, Backlog, Someday and Issues SHALL accept `q` and the filter parameters `view-filters` describes, and Backlog, Someday and Issues SHALL also accept `page`. Search SHALL match title and notes using the store's search rules. An empty search SHALL mean no search. Missing page SHALL mean 1. Each page of Backlog, Someday and Issues SHALL contain at most 30 issues; Today SHALL NOT page. Filters SHALL combine with AND and SHALL never replace the view's locked filters that `views` describes. An issue without a project, labels, people or a due date SHALL remain visible when those filters are unset.

The page SHALL provide a labelled search input in the view header's tools row and the filter popover and chips `view-filters` describes. The search input SHALL submit by GET, keeping every other parameter of the request but `page`, and SHALL reset to page 1.

Filtering SHALL use GET and work without JavaScript. Filter links, chip links and paging links SHALL preserve every other parameter of the request; changing a filter or the search SHALL reset to page 1. Paging SHALL expose previous/next navigation where applicable and the matching total. A page beyond the last SHALL redirect, with status 302, to the last valid page, which is page 1 when nothing matches, keeping every filter. Unknown or repeated parameters, invalid filter values as `view-filters` describes, invalid page values, paging overflow and invalid search input SHALL return status 400 with an HTML explanation naming the input. User-provided values SHALL be escaped as text. Non-GET requests to a page route SHALL retain the existing method-not-allowed behavior, except the POST routes `pick-actions` describes. Reads SHALL record no mutation history.

#### Scenario: Combined filters
- **WHEN** `/backlog?q=review&project=2&person=3` is opened
- **THEN** only backlog issues matching all three filters appear, the search box holds "review", and chips show the project and the person

#### Scenario: Paging keeps the selection
- **WHEN** 35 someday issues match a search and the next-page link is followed
- **THEN** page 2 shows the remaining 5, retains the search and offers a previous-page link

#### Scenario: Invalid filter
- **WHEN** a work-list page receives a repeated parameter, unknown parameter, malformed ID, page 0, an overflowing page, or search text rejected by the store
- **THEN** it returns HTML status 400 naming the invalid input and changes no records

#### Scenario: Selector options beyond the default page
- **WHEN** more than 30 people or projects exist
- **THEN** the Person and Project submenus include those beyond the first service page

#### Scenario: Missing selection and empty page
- **WHEN** a valid unknown project id is filtered on
- **THEN** the page returns status 200 with no matching rows, shows a chip naming the id and offers a Reset link

#### Scenario: Searching keeps the filters
- **WHEN** the search box on `/issues?status=all&priority=high&page=3` submits "plan"
- **THEN** the request is `/issues?priority=high&q=plan&status=all`, with no page

#### Scenario: Page beyond the last
- **WHEN** 35 someday issues match a search and `/someday?q=maybe&page=99` is requested
- **THEN** the response is status 302 with `Location` `/someday?page=2&q=maybe`, which shows the remaining 5 with the search kept

#### Scenario: Page past an empty list
- **WHEN** nothing matches and `/backlog?page=3` is requested
- **THEN** the response is status 302 with `Location` `/backlog?page=1`, which shows the empty state

### Requirement: List fragments
A request with the header `HX-Request: true` to `GET /today`, `GET /backlog`, `GET /someday` or `GET /issues` SHALL be answered, with the status and content type the full page has, with only the list panel: the one `section` that holds the view's count, its rows and its paging, as the full page contains it but for the `autofocus` attribute, followed by the view header out of band as `view-filters` describes and the status update `htmx-extension` describes, with no document, head, menu or other layout around them. The same request without the header SHALL be answered with the full page. An error answered to a request with that header, whatever page route it was made to, SHALL be the error section, with `autofocus` and its status update, and nothing else, with the status the full error page has. Every page answer SHALL carry `Vary: HX-Request`. A fragment SHALL carry the same Content-Security-Policy as a page, and reading one SHALL record no history.

#### Scenario: Panel only
- **WHEN** `GET /backlog?q=review` is requested with `HX-Request: true`
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, begins with the work-list section, holds no `<html`, `<head` or menu, and, once its `autofocus` attribute and the out-of-band header and status update that follow are removed, appears verbatim inside the full page answer to the same request without the header

#### Scenario: Each list
- **WHEN** `/today`, `/backlog`, `/someday` and `/issues` are requested with `HX-Request: true`
- **THEN** each answers its own panel, and a row's pick or unpick form in it posts with a `next` naming that request's path and query

#### Scenario: Errors are sections
- **WHEN** a pick of a doing issue's unpick, an unknown issue's pick and a malformed id are posted with `HX-Request: true`
- **THEN** each answers its page's status with the problem section and its status update alone, and without the header answers the full error page

#### Scenario: Cached apart
- **WHEN** any page route is requested, with and without `HX-Request`
- **THEN** both answers carry `Vary: HX-Request`
