# pick-actions Specification

## Purpose

Lets the owner pick an issue for Today, or take it out, from a row on a page, as a plain form post that works without script. These are the first writes the pages make.

## Requirements

### Requirement: Pick and unpick routes
`POST /issues/{id}/pick` SHALL pick the issue for today and `POST /issues/{id}/unpick` SHALL take its pick away, each as the store's own update of the issue's Today flag, so every store rule about picking applies unchanged. A write SHALL record the entry point `web` and no reason. The routes SHALL need no request body; a form field `next` MAY name where to go afterwards. A successful request SHALL answer status 303 with `Location` set to `next` when `next` is `/today`, `/backlog`, `/someday` or `/issues` alone or followed by `?` and a query, or an issue page, `/issues/` followed by digits and nothing else, and to `/today` otherwise, including when `next` is missing, is another address, begins `//`, holds a scheme, or names another route under `/issues/`. The status and priority routes SHALL return as these do. Picking an issue already picked, and unpicking one that is not, SHALL change nothing, record no history and advance no revision, and SHALL answer as a success.

#### Scenario: Pick from the backlog
- **WHEN** open issue 4, not picked, is posted to `/issues/4/pick` with `next` `/backlog?q=review`
- **THEN** the response is status 303 with `Location` `/backlog?q=review`, issue 4 is picked for today, and its changeset has entry point `web`

#### Scenario: Unpick from Today
- **WHEN** open issue 4, picked, is posted to `/issues/4/unpick` with `next` `/today`
- **THEN** the response is status 303 with `Location` `/today` and issue 4 is not picked

#### Scenario: Already in the wanted state
- **WHEN** picked issue 4 is posted to `/issues/4/pick`, and unpicked issue 5 to `/issues/5/unpick`
- **THEN** both answer status 303, and neither issue's revision nor the history changed

#### Scenario: Nowhere else to go
- **WHEN** `/issues/4/pick` is posted with `next` `https://example.com/`, then `//example.com/`, then `/design`, then no `next`
- **THEN** each answers status 303 with `Location` `/today`

#### Scenario: Refused by the store
- **WHEN** a doing issue is posted to its `/unpick`, and a done issue and a someday issue to their `/pick`
- **THEN** each answers status 400 with an HTML error page naming `today` and the store's public message, and the issue is unchanged

#### Scenario: Back to an issue page
- **WHEN** issue 4 is posted to `/issues/4/pick` with `next` `/issues/4`, and then with `next` `/issues/4/context`
- **THEN** the first answers status 303 with `Location` `/issues/4`, and the second with `Location` `/today`

### Requirement: Pick routes for an issue that is not there
An id with no live issue SHALL answer the pages' 404 and a malformed id SHALL answer status 400 naming the id, as the context route does, and change nothing. Any method other than POST to a pick or unpick route SHALL answer 405 with `Allow: POST`. A POST from another origin SHALL be refused by the server's request protection before the page sees it, and change nothing.

#### Scenario: Unknown or deleted issue
- **WHEN** `/issues/9999/pick` is posted, and a deleted issue is posted to its `/unpick`
- **THEN** each answers the pages' 404 and nothing is written

#### Scenario: Malformed id
- **WHEN** `/issues/abc/pick` is posted
- **THEN** the response is status 400 with an HTML explanation naming the id

#### Scenario: Wrong method
- **WHEN** `GET /issues/4/pick` is requested
- **THEN** the response is status 405 with `Allow: POST`, and issue 4 is unchanged

#### Scenario: Cross-origin post
- **WHEN** a POST to `/issues/4/pick` carries `Sec-Fetch-Site: cross-site`
- **THEN** it is refused as `forbidden` and issue 4 is unchanged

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
- **THEN** every pick and unpick form carries `hx-boost`, `hx-target` naming the closest `section`, `hx-swap` of `outerHTML`, `hx-push-url` set so that no history entry is added, `hx-disabled-elt` naming its own button, and `hx-sync` naming the closest `section` with the replace strategy, and no other element on the page carries an `hx-` attribute except the priority forms `priority-actions` describes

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
