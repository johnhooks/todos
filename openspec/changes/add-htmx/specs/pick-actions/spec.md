## MODIFIED Requirements

### Requirement: Pick actions on rows
A row SHALL carry the pick action when its issue is open or waiting and not picked, and the unpick action when its issue is picked and not doing; no row SHALL carry both, and a doing, someday, closed or deleted issue SHALL carry neither. Each action SHALL be a form posting to the issue's route with a `next` naming the page's own path and query, holding one icon button in the actions area beside copy context, named "Pick for today" or "Unpick" by visually hidden text and a title. Each form SHALL be boosted and target the list panel it is in, so with script it updates that panel in place as the next requirement says, and without script the button SHALL submit the form as a plain post. The design page and every experiment SHALL draw each as a disabled button outside any form, so a made-up issue can never change a real one that shares its id.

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
- **THEN** every pick and unpick form carries `hx-boost`, `hx-target` naming the closest `section`, `hx-swap` of `outerHTML`, and `hx-push-url` set so that no history entry is added, and no other element on the page carries an `hx-` attribute

#### Scenario: Design page is inert
- **WHEN** `GET /design` and an experiment that draws rows are requested
- **THEN** every pick or unpick button on them is disabled and sits in no form

## ADDED Requirements

### Requirement: Pick actions update the list in place
With script, a pick or unpick SHALL post the form and replace the list panel the row was in with the panel the server answers for the page the redirect leads to, so the issue leaves the list it was in, the matching total and every other row in the panel follow the server's list, and a paged list refills from the next page. The menu, the title, the address, the scroll position and the history SHALL stay as they were: no history entry is added. A refused request SHALL show the error message in place of the panel. Without script the same form SHALL post and navigate to that page. A boosted post SHALL record the same write, with entry point `web`, as the plain post.

#### Scenario: A row leaves a paged list
- **WHEN** 35 open backlog issues exist, the first of page 1 is picked, and `/backlog` is then requested with `HX-Request: true`
- **THEN** the panel shows 30 rows without the picked issue, the 31st issue now among them, and a total of 34

#### Scenario: The last row of the last page
- **WHEN** 31 open backlog issues exist, the only one on page 2 is posted to its pick with `next` `/backlog?page=2`, and the redirect is followed with `HX-Request: true`
- **THEN** the redirect leads to `/backlog?page=1`, whose panel shows the 30 that remain and rows whose `next` is `/backlog?page=1`

#### Scenario: In place in a browser
- **WHEN** a pick is activated in a browser that runs scripts
- **THEN** only the list panel changes, the menu, scroll position and address are unchanged, no history entry is added, and a refused pick shows the store's message where the list was
