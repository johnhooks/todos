## MODIFIED Requirements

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
