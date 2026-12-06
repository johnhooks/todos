## MODIFIED Requirements

### Requirement: Status glyph and menu on rows
On Today, Backlog and Someday each row SHALL have a status button after the issue's id, which follows the priority button, and before the row's preview and title, drawn as a circle glyph: an empty circle for open, a half-filled circle for doing, a circle with a pause for waiting and a dashed circle for someday. The button SHALL be named "Status: {name}, change" by visually hidden text and a title, with the name as the issue's status in words, have a touch area at least 24 CSS pixels square, and open a menu, a native popover (`popover` and `popovertarget`) shown beside the button, so that opening, closing by Escape or by activating elsewhere, and returning focus to the button need no script. The menu SHALL hold, in this order, a choice for open, for doing, for someday, for done and for dropped, each showing its name as visible text, "Open", "Doing", "Someday", "Done" or "Dropped", beside its glyph; done shows a circle with a check and dropped a circle with a cross. Every row's menu SHALL hold all five choices, someday included, since the store clears a pick when an issue becomes someday. Waiting SHALL NOT be a choice. The current status's choice SHALL be marked by a thin dashed edge and by `aria-current`, so a waiting issue's menu marks none. The open, doing and someday choices SHALL each be a form posting to the issue's status route with the status and a `next` naming the page's own path and query, boosted with the same attributes as the pick forms, so with script a choice updates the list panel in place as `pick-actions` says for a pick, and without script it submits as a plain post. The done and dropped choices SHALL each be a button, not a form, that loads the issue's confirm route for that status into the modal dock with `hx-get`, `hx-target` naming `#modal` and `hx-swap` of `modal`, and that also hides the menu, so the menu is not left open behind the dialog. The glyph SHALL be drawn muted for open, waiting and someday; the glyph for doing SHALL take a colour role of its own, a purple defined in the light and the dark palette, never the accent or alert colour, and each glyph SHALL contrast by at least 4.5:1 with the background behind it in both palettes, the shape alone naming the status without colour. The button and the menu SHALL be flat: a thin line, no shadow and no transition, from the colour roles and not colour values, never the alert colour, with every choice at least 24 CSS pixels tall.

#### Scenario: A button on every row
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested with open, doing, waiting and someday issues
- **THEN** each row's status is a button after its id, which follows its priority button, naming "Status: {name}, change", showing the empty, half-filled, paused or dashed circle, with a `popovertarget` naming that row's own menu

#### Scenario: The choices
- **WHEN** a row is requested
- **THEN** its menu holds Open, Doing, Someday, Done and Dropped in that order, the first three forms posting to `/issues/{id}/status` with their status and `next` the page's path and query, and the last two buttons carrying `hx-get` for `/issues/{id}/confirm` with `status` `done` or `dropped`, `hx-target` `#modal`, `hx-swap` `modal` and a `popovertarget` naming the menu with the action hide

#### Scenario: Someday on every row
- **WHEN** a row that is picked for today, a doing row and a someday row are requested
- **THEN** each menu holds a Someday choice

#### Scenario: The current choice is marked
- **WHEN** a row whose issue is doing is requested, and a row whose issue is waiting
- **THEN** only the Doing choice of the first carries `aria-current`, the second menu marks none, and neither menu has a Waiting choice

#### Scenario: Boosted like pick
- **WHEN** a work page is requested
- **THEN** the open, doing and someday choice forms carry `hx-boost`, `hx-target` naming the closest `section`, `hx-swap` of `outerHTML`, `hx-push-url` set so that no history entry is added, `hx-disabled-elt` naming its own button, and `hx-sync` naming the closest `section` with the replace strategy

#### Scenario: Colours in both palettes
- **WHEN** the stylesheet is read
- **THEN** the doing glyph takes a purple role of its own that exists in the light and the dark palette, and each glyph's colour contrasts by at least 4.5:1 with its background in both

#### Scenario: Flat
- **WHEN** the stylesheet is read
- **THEN** the status button's and menu's rules declare no box shadow and no transition, name colours only through the stylesheet's roles, never name the alert colour, and mark the current choice with a dashed outline
