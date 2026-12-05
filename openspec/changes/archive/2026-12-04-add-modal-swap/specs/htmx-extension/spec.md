## ADDED Requirements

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
