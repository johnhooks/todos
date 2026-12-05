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
- **THEN** every pick and unpick form carries `hx-boost`, `hx-target` naming the closest `section`, `hx-swap` of `outerHTML`, `hx-push-url` set so that no history entry is added, `hx-disabled-elt` naming its own button, and `hx-sync` naming the closest `section` with the replace strategy, and no other element on the page carries an `hx-` attribute except the priority forms `priority-actions` describes

#### Scenario: Design page is inert
- **WHEN** `GET /design` and an experiment that draws rows are requested
- **THEN** every pick or unpick button on them is disabled and sits in no form
