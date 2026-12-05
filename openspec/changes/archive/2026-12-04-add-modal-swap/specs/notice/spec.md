## MODIFIED Requirements

### Requirement: The notice part
A notice SHALL be a `dialog` element with the class `notice`, holding a heading, a paragraph with the message, and a form with `method="dialog"` holding a Close button and, when the notice offers one, a Retry button. It SHALL be drawn flat: a thin line outline, the view's background, no shadow and no transition, from the stylesheet's colour roles and not colour values, never in the alert colour, and a backdrop of the frame colour that dims the page. It SHALL follow the light and dark palettes with enough contrast, and its controls SHALL be at least 24 CSS pixels square to touch. The server SHALL render a notice from one component, and script SHALL make one by cloning a template the server renders from that same component, so the two cannot differ. Text SHALL be set as text, never as markup.

#### Scenario: One markup contract
- **WHEN** a page with rows is requested, and the design page
- **THEN** the page with rows holds one `template` whose content is a `dialog.notice` with a heading, a message paragraph and a `method="dialog"` form with Close and Retry, and the design page draws a server-rendered notice with the same structure and classes

#### Scenario: Flat, in roles
- **WHEN** the stylesheet is read
- **THEN** the notice rules declare no box shadow and no transition, name colours only through the stylesheet's roles
