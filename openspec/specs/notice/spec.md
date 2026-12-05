# notice Specification

## Purpose
A modal notice for a request that got no answer: one markup contract that the server renders and script clones, drawn flat in the design system's roles, with Retry and Close.

## Requirements

### Requirement: The notice part
A notice SHALL be a `dialog` element with the class `notice`, holding a heading, a paragraph with the message, and a form with `method="dialog"` holding a Close button and, when the notice offers one, a Retry button. It SHALL be drawn flat: a thin line outline, the view's background, no shadow and no transition, from the stylesheet's colour roles and not colour values, with a dashed outline when it reports a failure, never in the alert colour, and a backdrop of the frame colour that dims the page. It SHALL follow the light and dark palettes with enough contrast, and its controls SHALL be at least 24 CSS pixels square to touch. The server SHALL render a notice from one component, and script SHALL make one by cloning a template the server renders from that same component, so the two cannot differ. Text SHALL be set as text, never as markup.

#### Scenario: One markup contract
- **WHEN** a page with rows is requested, and the design page
- **THEN** the page with rows holds one `template` whose content is a `dialog.notice` with a heading, a message paragraph and a `method="dialog"` form with Close and Retry, and the design page draws a server-rendered notice with the same structure and classes

#### Scenario: Flat, in roles
- **WHEN** the stylesheet is read
- **THEN** the notice rules declare no box shadow and no transition, name colours only through the stylesheet's roles, and give a failure notice a dashed outline

### Requirement: A failed request shows a notice
With script, a boosted request that gets no response from the server, whether the connection failed, the server did not answer or the request timed out, SHALL show a modal notice made from the template, titled that the change could not be sent, with a message that nothing was changed on the page and the issue may not have been updated, and with Retry and Close. The notice SHALL be modal: the page behind it is inert and focus stays within it. Escape and Close SHALL close it and return focus to the element that was focused before, and Retry SHALL close it and submit the failed form again through the same boosted path. A response with any status, including a refusal, is a response and SHALL NOT show a notice. At most one notice SHALL be open; a failure while one is open SHALL not open another. Without script nothing changes: the form posts as a plain form.

#### Scenario: The server is down
- **WHEN** a pick is activated in a browser that runs scripts and the server does not answer
- **THEN** a modal notice with Retry and Close is shown, focus is in it, and the list is unchanged

#### Scenario: Retry
- **WHEN** the notice's Retry is activated after the server is back
- **THEN** the notice closes and the form is submitted again, so the list updates in place as for any pick

#### Scenario: Close returns focus
- **WHEN** the notice is closed with Escape or Close
- **THEN** it is removed and focus is on the button that was activated

#### Scenario: A refusal is not a failure
- **WHEN** a boosted unpick is refused with status 400
- **THEN** the error section replaces the panel as before and no notice is shown
