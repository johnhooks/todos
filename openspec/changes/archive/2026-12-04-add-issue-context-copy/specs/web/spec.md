## MODIFIED Requirements

### Requirement: Serving the pages
`todos serve` SHALL serve the pages on the address it serves the HTTP API, behind the local request protection `http-api` describes. Every path not under `/api/`, and other than `/healthz` and `/mcp`, SHALL belong to the pages. A page SHALL answer as HTML with the content type `text/html; charset=utf-8`, and with a Content-Security-Policy that allows only a stylesheet, a script and requests from the server itself and permits form submissions only to the server itself, and forbids the page being framed; an experiment's page SHALL instead forbid scripts and allow inline styles, and nothing more. A page SHALL load nothing from another address, and SHALL carry no inline script. `GET /` SHALL redirect to `/today`.

#### Scenario: Root goes to Today
- **WHEN** `GET /` is requested
- **THEN** the response is status 302 with `Location` `/today`

#### Scenario: Nothing from elsewhere
- **WHEN** `GET /today` is requested
- **THEN** the response is status 200 with content type `text/html; charset=utf-8`, and its Content-Security-Policy allows a stylesheet, a script and requests from the server, permits same-origin forms, forbids framing, and allows no other resource loads

#### Scenario: No inline script
- **WHEN** each page is requested
- **THEN** no `<script>` element in it holds code, no element carries an event-handler attribute, and every script it loads is from `/assets/`

## ADDED Requirements

### Requirement: Issue actions and copy context
Every issue on the Today, Backlog and Someday pages and on the design page's issue example SHALL end with an actions area, which for now holds one icon action: copy context, a link to that issue's `/issues/{id}/context`. An action SHALL be an icon with no visible label in a flat button with a thin outline and the row's own background, SHALL carry an accessible name and a title ("Copy context" for this one), SHALL be visible without hover, reachable and activated by keyboard, have a touch area at least 24 CSS pixels square, and SHALL follow the light and dark palettes with enough contrast against the row. With script, activating copy context SHALL write the text that address serves to the clipboard, without leaving the page, show a check in place of the icon for a moment and announce "Copied" to assistive technology; when the text cannot be fetched or written, it SHALL do nothing but follow the link, so the text is shown. Without script it SHALL be that link.

#### Scenario: Actions on every issue
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested with issues on each
- **THEN** every issue ends with an actions area holding a link named "Copy context" whose address is `/issues/{id}/context` for that issue, with no visible text label, and each page loads the copy script from `/assets/copy.js`

#### Scenario: Works without script
- **WHEN** the copy-context action is followed in a browser that runs no script
- **THEN** the browser shows the issue's context text

#### Scenario: Copying
- **WHEN** the copy-context action is activated in a browser that runs scripts
- **THEN** the clipboard holds exactly the text `/issues/{id}/context` serves, the page has not navigated, the icon shows a check until it reverts, and "Copied" is announced
