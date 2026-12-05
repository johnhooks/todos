## MODIFIED Requirements

### Requirement: Page scripts
A page that draws issues SHALL load exactly three scripts, `/assets/htmx.min.js`, `/assets/copy.js` and `/assets/htmx-todos.js`, in that order, all from the server itself, and no other. The htmx script SHALL be the release the server records as pinned, byte for byte, with its version, SHA-256 and licence recorded beside it. Such a page SHALL carry a `htmx-config` meta tag whose JSON turns off `eval`, scripts in swapped content, the inline indicator styles, the history cache, scrolling on a boosted swap and sending a history restore as an htmx request, restricts requests to the server itself, sets a request timeout of 15000 milliseconds, and has a response of status 4xx or 5xx swapped like any other, so an error section is shown, and its `body` SHALL carry `hx-ext="todos"` as `htmx-extension` says. Only an element that opts in with `hx-boost` SHALL be handled by htmx; links, filter forms and every other form SHALL behave as without it. A page that draws no issues, and every experiment, SHALL load none of the scripts.

#### Scenario: Scripts on a page with rows
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested
- **THEN** each loads `/assets/htmx.min.js`, `/assets/copy.js` and `/assets/htmx-todos.js` in that order and no other script, and carries a `htmx-config` whose JSON sets `allowEval`, `allowScriptTags`, `includeIndicatorStyles`, `scrollIntoViewOnBoost` and `historyRestoreAsHxRequest` to false, `historyCacheSize` to 0, `selfRequestsOnly` to true and `timeout` to 15000, and has 4xx and 5xx responses swapped

#### Scenario: The pinned release
- **WHEN** `/assets/htmx.min.js` is requested
- **THEN** it is served as JavaScript and its SHA-256 equals the pinned release's recorded SHA-256

#### Scenario: Pages without rows
- **WHEN** the error page and an experiment are requested
- **THEN** neither loads a script

#### Scenario: Only opt-in forms
- **WHEN** a work page is requested
- **THEN** the only elements carrying an `hx-` attribute are the pick, unpick and priority forms and the `body`'s `hx-ext`

#### Scenario: The swap script is served
- **WHEN** `/assets/htmx-todos.js` and `/assets/swap.js` are requested
- **THEN** the first is served as JavaScript and the second is not served, since the extension replaced it

### Requirement: List fragments
A request with the header `HX-Request: true` to `GET /today`, `GET /backlog` or `GET /someday` SHALL be answered, with the status and content type the full page has, with only the list panel: the one `section` that holds the page's bar, its filters, its rows and its paging, as the full page contains it but for the `autofocus` attribute and followed by the status update `htmx-extension` describes, with no document, head, menu or layout around it. The same request without the header SHALL be answered with the full page. An error answered to a request with that header, whatever page route it was made to, SHALL be the error section, with `autofocus` and its status update, and nothing else, with the status the full error page has. Every page answer SHALL carry `Vary: HX-Request`. A fragment SHALL carry the same Content-Security-Policy as a page, and reading one SHALL record no history.

#### Scenario: Panel only
- **WHEN** `GET /backlog?q=review` is requested with `HX-Request: true`
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, begins with the work-list section, holds no `<html`, `<head` or menu, and, once its `autofocus` attribute and the status update that follows are removed, appears verbatim inside the full page answer to the same request without the header

#### Scenario: Each list
- **WHEN** `/today`, `/backlog` and `/someday` are requested with `HX-Request: true`
- **THEN** each answers its own panel, and a row's pick or unpick form in it posts with a `next` naming that request's path and query

#### Scenario: Errors are sections
- **WHEN** a pick of a doing issue's unpick, an unknown issue's pick and a malformed id are posted with `HX-Request: true`
- **THEN** each answers its page's status with the problem section and its status update alone, and without the header answers the full error page

#### Scenario: Cached apart
- **WHEN** any page route is requested, with and without `HX-Request`
- **THEN** both answers carry `Vary: HX-Request`
