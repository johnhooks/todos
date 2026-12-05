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
A list panel or an error section answered to a request htmx made, a request with the header `HX-Request: true`, SHALL carry `autofocus` and `tabindex="-1"`, so that htmx moves focus to the new panel when it is swapped in, and SHALL be followed in the same answer by an out-of-band element for the page's status region: `p` with `id="swap-status"` and `hx-swap-oob="innerHTML"` holding the panel's name and its count, as the bar shows them ("Backlog, 31 found", "Today, 5 picked"), or an error section's title. The same panel in a full page answer SHALL carry neither `autofocus` nor the out-of-band element, so loading a page leaves focus where the browser puts it. The status region itself SHALL stay in the layout, outside the panel, as a polite `role="status"` region, so it is not replaced by the swap. Script of ours SHALL NOT move focus after a swap or write the announcement, except to put focus back on a choice in a popover it opens again, as Popovers stay open across a swap says.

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

### Requirement: The modal dock
A page that draws issues, and the design page, SHALL carry one empty `div` with `id="modal"` outside any panel. A list panel or error section answered to a request htmx made SHALL be followed in the same answer by an out-of-band empty `div` with `id="modal"`, `hx-swap-oob="true"`, so a swapped panel removes any dialog the dock holds. A full page answer SHALL carry the dock empty and no out-of-band element.

#### Scenario: The dock is empty on a page
- **WHEN** `GET /today`, `GET /backlog`, `GET /someday` and `GET /design` are requested
- **THEN** each holds exactly one `div` with `id="modal"` and no content, outside any `section`

#### Scenario: A fragment clears the dock
- **WHEN** `GET /backlog` is requested with `HX-Request: true`
- **THEN** the answer ends with an empty `div` with `id="modal"` and `hx-swap-oob="true"`

### Requirement: The modal swap style
The `todos` extension SHALL define the swap style `modal`. A request whose `hx-swap` is `modal` and whose `hx-target` is the dock SHALL replace the dock's content with what the server answered, open the dialog in it as a modal, so that the page behind is inert and focus is in the dialog, on the element with `autofocus` if there is one and otherwise the first control, and SHALL remove the dialog from the page when it closes. Escape and Cancel SHALL close it without a request and return focus to the control that opened it. An answer that holds no dialog SHALL change nothing. The extension SHALL NOT evaluate any script in the answer.

#### Scenario: Opened from the server
- **WHEN** a control with `hx-get`, `hx-target="#modal"` and `hx-swap="modal"` is activated and the server answers a confirm dialog
- **THEN** the dialog is open as a modal, the page behind it is inert, and focus is in the dialog

#### Scenario: Closed
- **WHEN** the dialog is closed with Escape or Cancel
- **THEN** no request is made, the dialog is gone from the page and focus is on the control that opened it

#### Scenario: Replaced
- **WHEN** a second dialog is opened from the same control after the first
- **THEN** the dock holds only the second

#### Scenario: Cleared by a swapped panel
- **WHEN** a dialog is open and a panel fragment is swapped in
- **THEN** the dialog is gone and the page behind it is usable

### Requirement: A failed request that is not a form post
With the extension active, a request from the page that is not a form post and gets no answer, because the connection failed or the request timed out, SHALL open the notice, made as the failure notice is, titled that the server did not answer, with the message that nothing was changed, and with Retry and Close. Retry SHALL close it and repeat the request by activating the control that made it. Close and Escape SHALL return focus to that control. A form post that gets no answer SHALL keep the notice `htmx-extension` already describes.

#### Scenario: A dialog that cannot load
- **WHEN** the control that opens a dialog is activated and the server does not answer
- **THEN** the notice titled that the server did not answer is shown with Retry and Close, no dialog is shown, and nothing was changed

#### Scenario: Retry loads it
- **WHEN** Retry is activated after the server is back
- **THEN** the notice closes and the dialog opens as a modal

### Requirement: Popovers stay open across a swap
When a request htmx made is answered with a view header out of band, every popover in the header that was open before the swap SHALL be open again as soon as the new header is in, before the page is next drawn, so no frame shows it closed, menu before submenu, each anchored to its button as if the button had opened it, so the header's popovers stay open while values are chosen. If focus was on a choice in one of them, it SHALL go back, once the swap has settled, to the choice in the same place in the reopened popover, without scrolling the page. Escape SHALL close a reopened popover and return focus to its button, as for a popover its button opened. Nothing SHALL be reopened when no popover was open, and a page loaded without script SHALL open none.

#### Scenario: Two values in a row
- **WHEN** Filter, Priority and High are chosen on Backlog, and then Medium in the same submenu
- **THEN** after each swap the filter menu and the Priority submenu are open, focus is on the value just chosen, and the address is `/backlog?priority=high` and then `/backlog?priority=high,medium`

#### Scenario: Escape after a choice
- **WHEN** a value has been chosen and the menu and submenu are open again
- **THEN** Escape closes the submenu with focus on its field, and Escape again closes the menu with focus on the Filter button

#### Scenario: Scroll kept
- **WHEN** a filter is chosen from the popover with the page scrolled
- **THEN** the page is scrolled as it was once the popovers are open again

### Requirement: The Done and dropped fold stays open across a swap
When a request htmx made is answered with Today's list panel, and the Done and dropped fold was open before the swap, it SHALL be open in the new panel, before the page is next drawn, so a pick, a status or priority change or a filter does not fold it. A fold that was closed SHALL stay closed, and a page loaded without script SHALL draw it folded.

#### Scenario: Open across a pick
- **WHEN** the Done and dropped fold is opened on Today and an issue is then picked or unpicked in a browser that runs scripts
- **THEN** the new panel's fold is open

#### Scenario: Closed stays closed
- **WHEN** the fold is closed and an issue is marked done from Today in a browser that runs scripts
- **THEN** the new panel's fold is closed and its count has grown by one

### Requirement: The selected issue
With the extension active on a view's page, choosing an issue to select, a row's title or the issue panel's parent, sub-issue or relation, SHALL mark that issue's row as the selected one, and take the mark from the row that had it, in the same task, before the request is sent; if the request gets no answer or an error answer, the marks SHALL return to the rows that had them. The extension SHALL know which issue is selected from the page's own panel, which names its issue only when it was selected on the page, and SHALL send it as the header `Todos-Issue` on every request from the page, so the server draws the panel and the row's mark on it; with none selected, as after a page load, it SHALL send none. While a selection's answer is outstanding past 150 ms, the extension SHALL mark the panel as waiting, which the stylesheet dims without motion. It SHALL NOT find either by a styling class.

#### Scenario: Marked at once
- **WHEN** issue 7 is selected on Backlog and issue 12's title is chosen in a browser that runs scripts
- **THEN** issue 12's row is marked and issue 7's is not before the answer arrives, and they stay so once it arrives

#### Scenario: A choice that fails
- **WHEN** issue 7 is selected and issue 12's title is chosen while the server does not answer
- **THEN** the notice opens and issue 7's row is marked again, issue 12's not

#### Scenario: Named on a list request
- **WHEN** issue 7 is selected and a filter is chosen
- **THEN** the filter's request carries `Todos-Issue: 7`
