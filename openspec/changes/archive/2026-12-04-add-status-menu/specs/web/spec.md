## MODIFIED Requirements

### Requirement: Page scripts
A page that draws issues SHALL load exactly three scripts, `/assets/htmx.min.js`, `/assets/copy.js` and `/assets/htmx-todos.js`, in that order, all from the server itself, and no other. The htmx script SHALL be the release the server records as pinned, byte for byte, with its version, SHA-256 and licence recorded beside it. Such a page SHALL carry a `htmx-config` meta tag whose JSON turns off `eval`, scripts in swapped content, the inline indicator styles, the history cache, scrolling on a boosted swap and sending a history restore as an htmx request, restricts requests to the server itself, sets a request timeout of 15000 milliseconds, and has a response of status 4xx or 5xx swapped like any other, so an error section is shown, and its `body` SHALL carry `hx-ext="todos"` as `htmx-extension` says. Only an element that opts in with `hx-boost`, or the status menu's buttons that load a confirm with `hx-get`, SHALL be handled by htmx; links, filter forms and every other form SHALL behave as without it. A page that draws no issues, and every experiment, SHALL load none of the scripts.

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
- **THEN** the only elements carrying an `hx-` attribute are the pick, unpick, priority and status forms, the status menu's done and dropped buttons, and the `body`'s `hx-ext`

#### Scenario: The swap script is served
- **WHEN** `/assets/htmx-todos.js` and `/assets/swap.js` are requested
- **THEN** the first is served as JavaScript and the second is not served, since the extension replaced it
