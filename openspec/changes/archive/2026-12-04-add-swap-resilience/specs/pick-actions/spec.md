## MODIFIED Requirements

### Requirement: Pick actions on rows
A row SHALL carry the pick action when its issue is open or waiting and not picked, and the unpick action when its issue is picked and not doing; no row SHALL carry both, and a doing, someday, closed or deleted issue SHALL carry neither. Each action SHALL be a form posting to the issue's route with a `next` naming the page's own path and query, holding one icon button in the actions area beside copy context, named "Pick for today" or "Unpick" by visually hidden text and a title. Each form SHALL be boosted and target the list panel it is in, SHALL disable its own button for as long as its request is in flight, and SHALL be synchronised with the other forms in its panel so that a newer request replaces an older one. With script it updates the panel in place as the next requirement says, and without script the button SHALL submit the form as a plain post. The design page and every experiment SHALL draw each as a disabled button outside any form, so a made-up issue can never change a real one that shares its id.

#### Scenario: Backlog rows pick
- **WHEN** `GET /backlog?q=review` is requested with open unpicked issues listed
- **THEN** each row holds a form posting to `/issues/{id}/pick` with `next` `/backlog?q=review`, a button named "Pick for today", and no unpick action

#### Scenario: Today rows unpick unless doing
- **WHEN** `GET /today` is requested with a picked issue and a doing issue
- **THEN** the picked issue's row holds a form posting to `/issues/{id}/unpick` with `next` `/today`, named "Unpick", and the doing issue's row holds neither action

#### Scenario: Someday rows offer neither
- **WHEN** `GET /someday` is requested with someday issues listed
- **THEN** no row holds a pick or unpick action

#### Scenario: Boosted forms
- **WHEN** `GET /backlog` and `GET /today` are requested with pickable and unpickable issues
- **THEN** every pick and unpick form carries `hx-boost`, `hx-target` naming the closest `section`, `hx-swap` of `outerHTML`, `hx-push-url` set so that no history entry is added, `hx-disabled-elt` naming its own button, and `hx-sync` naming the closest `section` with the replace strategy, and no other element on the page carries an `hx-` attribute

#### Scenario: Design page is inert
- **WHEN** `GET /design` and an experiment that draws rows are requested
- **THEN** every pick or unpick button on them is disabled and sits in no form

### Requirement: Pick actions update the list in place
With script, a pick or unpick SHALL post the form and replace the list panel the row was in with the panel the server answers for the page the redirect leads to, so the issue leaves the list it was in, the matching total and every other row in the panel follow the server's list, and a paged list refills from the next page. The menu, the title, the address, the scroll position and the history SHALL stay as they were: no history entry is added. A refused request SHALL show the error message in place of the panel. When the panel has been replaced, focus SHALL move to the new panel without scrolling, and a polite status region outside the panel SHALL say the panel's name and count, so a keyboard or screen-reader user keeps their place. The button SHALL be disabled from the click until the request ends, and enabled again if it ends without replacing the form, as when the request fails or times out. Without script the same form SHALL post and navigate to that page. A boosted post SHALL record the same write, with entry point `web`, as the plain post.

#### Scenario: A row leaves a paged list
- **WHEN** 35 open backlog issues exist, the first of page 1 is picked, and `/backlog` is then requested with `HX-Request: true`
- **THEN** the panel shows 30 rows without the picked issue, the 31st issue now among them, and a total of 34

#### Scenario: The last row of the last page
- **WHEN** 31 open backlog issues exist, the only one on page 2 is posted to its pick with `next` `/backlog?page=2`, and the redirect is followed with `HX-Request: true`
- **THEN** the redirect leads to `/backlog?page=1`, whose panel shows the 30 that remain and rows whose `next` is `/backlog?page=1`

#### Scenario: In place in a browser
- **WHEN** a pick is activated in a browser that runs scripts
- **THEN** only the list panel changes, the menu, scroll position and address are unchanged, no history entry is added, and a refused pick shows the store's message where the list was

#### Scenario: Focus and announcement
- **WHEN** a pick is activated by keyboard in a browser that runs scripts
- **THEN** focus is on the new panel, the status region reads the panel's name and count, and the next Tab reaches the first control in the panel

#### Scenario: Disabled while in flight
- **WHEN** a pick is activated and the server is slow to answer
- **THEN** the button is disabled until the answer arrives, and a second activation posts nothing

#### Scenario: Released on failure
- **WHEN** a pick is activated and the server does not answer
- **THEN** the button is enabled again once the request has failed, and the failure notice is shown

#### Scenario: A newer answer wins
- **WHEN** two picks on different rows are activated in quick succession and the first answer arrives last
- **THEN** the panel shown is the answer to the second
