## ADDED Requirements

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

## MODIFIED Requirements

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
