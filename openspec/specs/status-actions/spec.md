# status-actions Specification

## Purpose

Changing an issue's status from a row: the route that sets it, the confirmation that done and dropped go through with an optional comment, the status glyph and flat popover menu on live rows, and the in-place swap of the list panel.

## Requirements

### Requirement: Status route
`POST /issues/{id}/status` SHALL set the issue's status to the form field `status`, which SHALL be exactly one of `open`, `doing`, `someday`, `done` and `dropped`, as the store's own update of the issue's status, so every store rule about statuses, picking and closing applies unchanged. A form field `comment` MAY be given once; when it holds text it SHALL be recorded in the same write as the status change, attached to it, and when it is empty or only whitespace it SHALL be treated as not given. A write SHALL record the entry point `web` and no reason. The `status` field SHALL be required: a request with no `status`, more than one, `waiting`, or another value SHALL answer status 400 with an HTML explanation naming `status`, and change nothing; `waiting` SHALL be explained as needing someone to wait on, which this route does not take. A refusal by the store SHALL answer status 400 with the store's field and message. A form field `next` MAY name where to go afterwards, and a successful request SHALL answer status 303 with the same `Location` rule `pick-actions` gives for `next`. Setting the status an issue already has, with no comment, SHALL change nothing, record no history and advance no revision, and SHALL answer as a success. An issue that does not exist or is deleted SHALL answer as any page route does for one, and a malformed id SHALL answer status 400, as for pick. The route SHALL sit behind the same cross-origin protection as every other route.

#### Scenario: Set a status
- **WHEN** open issue 4 is posted to `/issues/4/status` with `status` `someday` and `next` `/backlog?q=review`
- **THEN** the response is status 303 with `Location` `/backlog?q=review`, issue 4 has status someday, and its changeset has entry point `web`

#### Scenario: Doing picks the issue
- **WHEN** open issue 4 that is not picked is posted with `status` `doing`
- **THEN** the issue is doing and picked for today

#### Scenario: Done with a comment
- **WHEN** a doing issue 4 is posted with `status` `done` and `comment` `Shipped in the release`
- **THEN** the issue is done and no longer picked, and one changeset holds the status change and a comment with that text

#### Scenario: Done without a comment
- **WHEN** issue 4 is posted with `status` `dropped` and a `comment` of only spaces
- **THEN** the issue is dropped and no comment was added

#### Scenario: The same status
- **WHEN** open issue 4 is posted with `status` `open` and no comment
- **THEN** the response is status 303, and neither the issue's revision nor the history changed

#### Scenario: A missing, repeated or unavailable status
- **WHEN** `/issues/4/status` is posted with no `status`, with `status` `done` twice, with `status` `waiting`, and with `status` `blocked`
- **THEN** each answers status 400 with an explanation naming `status`, the waiting one saying it needs someone to wait on, and the issue is unchanged

#### Scenario: Someday clears a pick
- **WHEN** a status of `someday` is posted for an issue that is picked for today
- **THEN** the issue is someday and no longer picked

#### Scenario: The store refuses
- **WHEN** a status of `done` is posted with a `comment` that holds a control character
- **THEN** the response is status 400 with the store's explanation naming `comment`, and the issue is unchanged

#### Scenario: No such issue
- **WHEN** `/issues/9999/status`, a deleted issue's route and `/issues/abc/status` are posted
- **THEN** the first two answer the pages' not-found response and the last answers status 400

### Requirement: Confirm route
`GET /issues/{id}/confirm` SHALL answer, for a live issue, the confirm dialog of `confirm-dialog` alone, not a page, with status 200 and the content type pages have, not open and not inert, to be loaded into the modal dock. The query SHALL give `status` exactly once as `done` or `dropped`, and MAY give `next`. The dialog's heading SHALL name the action, "Mark this issue done" or "Drop this issue", its message SHALL name the issue by its id and its title, set as text, and say that it leaves every list, it SHALL hold a comment field labelled "Comment, optional", and its confirm button SHALL be named for the action, "Mark done" or "Drop". Its form SHALL post to `/issues/{id}/status` with hidden fields `status` and `next`, the latter by the `Location` rule `pick-actions` gives, and SHALL target the list panel. The route SHALL read and write nothing else. A missing or repeated `status`, or one other than `done` or `dropped`, SHALL answer status 400 with an explanation naming `status`; an issue that does not exist or is deleted SHALL answer as any page route does for one; a malformed id SHALL answer status 400.

#### Scenario: Mark done
- **WHEN** `/issues/4/confirm?status=done&next=/today` is requested for open issue 4
- **THEN** the response is a `dialog.confirm` alone, not open, with the heading "Mark this issue done", a message naming issue 4 and its title, a comment field, a confirm button "Mark done", and a form posting to `/issues/4/status` with hidden `status` `done` and `next` `/today`

#### Scenario: Drop
- **WHEN** `/issues/4/confirm?status=dropped` is requested
- **THEN** the dialog's heading is "Drop this issue", its confirm button is "Drop", its hidden `status` is `dropped`, and its hidden `next` is `/today`

#### Scenario: Title is text
- **WHEN** the confirm of an issue whose title holds markup is requested
- **THEN** the title appears escaped

#### Scenario: Nothing is written
- **WHEN** a confirm is requested
- **THEN** the issue's revision and history are unchanged

#### Scenario: A bad request
- **WHEN** `/issues/4/confirm` is requested with no `status`, with `status=open`, and for `/issues/9999/confirm?status=done` and `/issues/abc/confirm?status=done`
- **THEN** the first two answer status 400 naming `status`, the third answers the pages' not-found response and the last answers status 400

### Requirement: The list panel can be targeted
Each list panel on Today, Backlog and Someday SHALL carry the `id` `list`, in the page and in the fragment, so that a form outside the panel, such as the confirm dialog's, can name it as its target. The panel's other markup SHALL be unchanged.

#### Scenario: The panel has an id
- **WHEN** `GET /today`, `GET /backlog` and `GET /someday` are requested, with and without `HX-Request: true`
- **THEN** the one panel section carries `id="list"`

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

### Requirement: A status change updates the list in place
With script, choosing open, doing or someday SHALL post the form and replace the list panel the row was in with the panel the server answers for the page the redirect leads to, so a row that the new status moves to another list or removes from this one leaves as the server's lists say, and the title, the address, the scroll position and the history SHALL stay as they were. Choosing done or dropped SHALL open the confirm dialog as a modal with focus in its comment field; Cancel and Escape SHALL close it without a request and put focus on the row's status button; confirming SHALL post it, replace the panel, remove the dialog, put focus on the new panel and announce its name and count, as for a pick. A refused request SHALL show the error message in place of the panel and remove the dialog. If a request that loads the confirm gets no answer, the notice of `htmx-extension` SHALL be shown, and if confirming gets no answer it SHALL be shown over the dialog, with Retry resubmitting the form and Close returning focus to the dialog.

#### Scenario: A row moves
- **WHEN** an open backlog issue is set to doing, and `/today` and `/backlog` are then requested with `HX-Request: true`
- **THEN** the backlog panel no longer holds it and the Today panel holds it as doing

#### Scenario: Done in a browser
- **WHEN** Done is chosen for a row in a browser that runs scripts, a comment is typed and the dialog is confirmed
- **THEN** the dialog is a modal with focus in the comment field, and after confirming only the list panel changes, the row is gone, the dialog is gone, focus is on the new panel, its name and count are announced, no history entry is added, and the issue has the comment

#### Scenario: Cancelled
- **WHEN** the dialog is closed with Cancel or Escape
- **THEN** no request is made, the dialog is gone, the menu is closed and focus is on the row's status button

#### Scenario: Confirming when the server is down
- **WHEN** the dialog is confirmed and the server does not answer
- **THEN** the notice with Retry and Close is shown over the dialog, and Close leaves the dialog open with focus in it

### Requirement: Made-up rows show the glyph and write nothing
The design page and every experiment SHALL draw a row's status as the glyph without the button, outside any form, so a made-up issue can never change a real one that shares its id, with a row for each of the four row glyphs on the design page, and the design page SHALL draw a status menu open in the flow, with its choices disabled and outside any form.

#### Scenario: Inert
- **WHEN** `GET /design` and an experiment that draws rows are requested
- **THEN** every row's status is not a button and sits in no form, the design page holds a row for each of open, doing, waiting and someday, and the status menu drawn there holds only disabled buttons outside any form
