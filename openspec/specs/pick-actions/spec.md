# pick-actions Specification

## Purpose

Lets the owner pick an issue for Today, or take it out, from a row on a page, as a plain form post that works without script. These are the first writes the pages make.

## Requirements

### Requirement: Pick and unpick routes
`POST /issues/{id}/pick` SHALL pick the issue for today and `POST /issues/{id}/unpick` SHALL take its pick away, each as the store's own update of the issue's Today flag, so every store rule about picking applies unchanged. A write SHALL record the entry point `web` and no reason. The routes SHALL need no request body; a form field `next` MAY name where to go afterwards. A successful request SHALL answer status 303 with `Location` set to `next` when `next` is `/today`, `/backlog` or `/someday` alone or followed by `?` and a query, and to `/today` otherwise, including when `next` is missing, is another address, begins `//`, or holds a scheme. Picking an issue already picked, and unpicking one that is not, SHALL change nothing, record no history and advance no revision, and SHALL answer as a success.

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
A row SHALL carry the pick action when its issue is open or waiting and not picked, and the unpick action when its issue is picked and not doing; no row SHALL carry both, and a doing, someday, closed or deleted issue SHALL carry neither. Each action SHALL be a form posting to the issue's route with a `next` naming the page's own path and query, holding one icon button in the actions area beside copy context, named "Pick for today" or "Unpick" by visually hidden text and a title. Without script the button SHALL submit the form. The design page and every experiment SHALL draw each as a disabled button outside any form, so a made-up issue can never change a real one that shares its id.

#### Scenario: Backlog rows pick
- **WHEN** `GET /backlog?q=review` is requested with open unpicked issues listed
- **THEN** each row holds a form posting to `/issues/{id}/pick` with `next` `/backlog?q=review`, a button named "Pick for today", and no unpick action

#### Scenario: Today rows unpick unless doing
- **WHEN** `GET /today` is requested with a picked issue and a doing issue
- **THEN** the picked issue's row holds a form posting to `/issues/{id}/unpick` with `next` `/today`, named "Unpick", and the doing issue's row holds neither action

#### Scenario: Someday rows offer neither
- **WHEN** `GET /someday` is requested with someday issues listed
- **THEN** no row holds a pick or unpick action

#### Scenario: Design page is inert
- **WHEN** `GET /design` and an experiment that draws rows are requested
- **THEN** every pick or unpick button on them is disabled and sits in no form
