# priority-actions Specification

## Purpose
Changing an issue's priority from a row: the route that sets it, the button and flat popover menu on live rows, and the in-place swap of the list panel, so a row moves where the server sorts it.

## Requirements

### Requirement: Priority route
`POST /issues/{id}/priority` SHALL set the issue's priority to the form field `priority`, which SHALL be exactly one of `none`, `urgent`, `high`, `medium` and `low`, as the store's own update of the issue's priority, so every store rule about priority applies unchanged. A write SHALL record the entry point `web` and no reason. The field SHALL be required: a request with no `priority`, more than one, or another value SHALL answer status 400 with an HTML explanation naming `priority`, and change nothing; an absent field SHALL NOT mean none. A form field `next` MAY name where to go afterwards, and a successful request SHALL answer status 303 with the same `Location` rule `pick-actions` gives for `next`. Setting the priority an issue already has SHALL change nothing, record no history and advance no revision, and SHALL answer as a success. An issue that does not exist or is deleted SHALL answer as any page route does for one, and a malformed id SHALL answer status 400, as for pick. The route SHALL sit behind the same cross-origin protection as every other route.

#### Scenario: Set a priority
- **WHEN** open issue 4 with priority none is posted to `/issues/4/priority` with `priority` `high` and `next` `/backlog?q=review`
- **THEN** the response is status 303 with `Location` `/backlog?q=review`, issue 4 has priority high, and its changeset has entry point `web`

#### Scenario: Back to none
- **WHEN** issue 4 with priority high is posted with `priority` `none`
- **THEN** the issue has no priority

#### Scenario: The same priority
- **WHEN** issue 4 with priority high is posted with `priority` `high`
- **THEN** the response is status 303, and neither the issue's revision nor the history changed

#### Scenario: A missing or unknown priority
- **WHEN** `/issues/4/priority` is posted with no `priority`, with `priority` `urgent` twice, and with `priority` `critical`
- **THEN** each answers status 400 with an explanation naming `priority`, and the issue is unchanged

#### Scenario: No such issue
- **WHEN** `/issues/9999/priority`, a deleted issue's route and `/issues/abc/priority` are posted
- **THEN** the first two answer the pages' not-found response and the last answers status 400

### Requirement: Priority button and menu on rows
On Today, Backlog and Someday each row's priority badge SHALL be a button that opens a menu, a native popover (`popover` and `popovertarget`) shown beside the button, so that opening, closing by Escape or by activating elsewhere, and returning focus to the button need no script. The button SHALL keep the badge's icon and look, be named "Priority: {name}, change" by visually hidden text and a title, and have a touch area at least 24 CSS pixels square. The menu SHALL hold one choice for each of the five priorities, in the order none, urgent, high, medium, low, each a form posting to the issue's priority route with the priority and a `next` naming the page's own path and query, holding one button with the priority's icon and its name as visible text, "No priority", "Urgent", "High", "Medium" or "Low". The current priority's choice SHALL be marked by a thin dashed edge and by `aria-current`, never by colour alone. The menu SHALL be flat: a thin line, the view's background, no shadow and no transition, from the colour roles and not colour values, never the alert colour, readable in light and dark, with every choice at least 24 CSS pixels tall. Each form SHALL be boosted with the same attributes as the pick forms, so with script a choice updates the list panel in place as `pick-actions` says for a pick, with the same disabled button, synchronisation, focus, announcement and failure notice, and without script a choice SHALL submit as a plain post. The design page and every experiment SHALL draw a row's priority as it is drawn without the button, outside any form, so a made-up issue can never change a real one that shares its id.

#### Scenario: A button on every row
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested with issues of each priority
- **THEN** each row's priority is a button with a `popovertarget` naming that row's own menu, named "Priority: {name}, change", and the menu is a `popover` holding five choices in order, each a form posting to `/issues/{id}/priority` with its priority and `next` the page's path and query

#### Scenario: The current choice is marked
- **WHEN** a row whose issue has priority medium is requested
- **THEN** only the Medium choice carries `aria-current`, and every choice shows its name as visible text beside its icon

#### Scenario: Boosted like pick
- **WHEN** a work page is requested
- **THEN** every choice form carries `hx-boost`, `hx-target` naming the closest `section`, `hx-swap` of `outerHTML`, `hx-push-url` set so that no history entry is added, `hx-disabled-elt` naming its own button, and `hx-sync` naming the closest `section` with the replace strategy

#### Scenario: The menu is flat
- **WHEN** the stylesheet is read
- **THEN** the menu's rules declare no box shadow and no transition, name colours only through the stylesheet's roles, and mark the current choice with a dashed outline

#### Scenario: Design page and experiments are inert
- **WHEN** `GET /design` and an experiment that draws rows are requested
- **THEN** every row's priority is not a button and sits in no form, and the priority menu drawn there holds only disabled buttons outside any form

### Requirement: A priority change updates the list in place
With script, choosing a priority SHALL post the form and replace the list panel the row was in with the panel the server answers for the page the redirect leads to, so a row that the new priority sorts, filters or pages elsewhere moves or leaves as the server's list says, and the menu, the title, the address, the scroll position and the history SHALL stay as they were. The row SHALL never be edited in the browser. A refused request SHALL show the error message in place of the panel. Without script the same form SHALL post and navigate to that page.

#### Scenario: The row moves
- **WHEN** a backlog of open issues sorted by priority has the first issue changed to low, and `/backlog` is then requested with `HX-Request: true`
- **THEN** the panel shows that issue after the issues of higher priority, and the total is unchanged

#### Scenario: In place in a browser
- **WHEN** a priority is chosen in a browser that runs scripts
- **THEN** only the list panel changes, focus is on the new panel and its name and count are announced, no history entry is added, and the row shows the new priority where the list now sorts it

#### Scenario: Escape and light dismiss
- **WHEN** the menu is open and Escape is pressed, or the page outside it is activated
- **THEN** the menu closes without a request and focus is on the priority button
