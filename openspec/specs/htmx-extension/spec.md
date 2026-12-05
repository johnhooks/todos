# htmx-extension Specification

## Purpose
The app's own behaviour around htmx, in one extension that a page switches on, so the pages need no other script that listens for htmx and no behaviour finds its target by a styling class.

## Requirements

### Requirement: The todos extension
A page that draws issues SHALL load one htmx extension named `todos` from `/assets/htmx-todos.js`, after htmx, and carry `hx-ext="todos"` on its `body`, so the extension is active for every request made from the page. The extension SHALL define itself with htmx's own extension API and SHALL NOT find any element by a styling class. A page that draws no issues, and every experiment, SHALL load neither the extension nor `hx-ext`. The extension SHALL be the only script of ours that handles htmx events.

#### Scenario: Switched on
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested
- **THEN** each loads `/assets/htmx-todos.js` after `/assets/htmx.min.js`, and its `body` carries `hx-ext="todos"`

#### Scenario: Pages without rows
- **WHEN** the error page and an experiment are requested
- **THEN** neither carries `hx-ext` or loads the extension

### Requirement: A panel answered to htmx takes focus and is announced
A list panel or an error section answered to a request htmx made, a request with the header `HX-Request: true`, SHALL carry `autofocus` and `tabindex="-1"`, so that htmx moves focus to the new panel when it is swapped in, and SHALL be followed in the same answer by an out-of-band element for the page's status region: `p` with `id="swap-status"` and `hx-swap-oob="innerHTML"` holding the panel's name and its count, as the bar shows them ("Backlog, 31 found", "Today, 5 picked"), or an error section's title. The same panel in a full page answer SHALL carry neither `autofocus` nor the out-of-band element, so loading a page leaves focus where the browser puts it. The status region itself SHALL stay in the layout, outside the panel, as a polite `role="status"` region, so it is not replaced by the swap. Script of ours SHALL NOT move focus after a swap or write the announcement.

#### Scenario: A fragment carries focus and announcement
- **WHEN** `GET /backlog` is requested with `HX-Request: true` and 31 open issues exist
- **THEN** the answer is the work-list section with `autofocus` and `tabindex="-1"`, followed by a `p` with `id="swap-status"` and `hx-swap-oob="innerHTML"` reading "Backlog, 31 found"

#### Scenario: An error is announced
- **WHEN** an unpick of a doing issue is posted with `HX-Request: true`
- **THEN** the answer is the problem section with `autofocus`, followed by the status update holding its title

#### Scenario: A full page carries neither
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested without `HX-Request`
- **THEN** no panel carries `autofocus`, no `hx-swap-oob` attribute appears in the answer, and the status region is empty

#### Scenario: Focus in a browser
- **WHEN** a pick is activated in a browser that runs scripts
- **THEN** focus is on the new panel without the page scrolling, the status region reads the panel's name and count, and the next Tab reaches the first control in the panel

### Requirement: The extension shows the failure notice
With the extension active, a request from the page that gets no answer, because the connection failed or the request timed out, SHALL open the notice as `notice` says: made from the page's template, modal, titled that the change could not be sent, with Retry and Close, at most one open at a time. Close and Escape SHALL return focus to the control that made the request, and Retry SHALL close the notice and submit the failed form again through the same boosted path. A response with any status is an answer and SHALL NOT open a notice.

#### Scenario: The server is down
- **WHEN** a pick is activated and the server does not answer
- **THEN** the notice with Retry and Close is shown, focus is in it, and the list is unchanged

#### Scenario: Retry and close
- **WHEN** Retry is activated after the server is back, and, separately, Close is activated
- **THEN** Retry closes the notice and the list updates in place as for any pick, and Close closes it with focus on the button that was activated

#### Scenario: A refusal is not a failure
- **WHEN** a boosted unpick is refused with status 400
- **THEN** the error section replaces the panel and no notice is shown
