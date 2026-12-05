# confirm-dialog Specification

## Purpose
A modal that asks for a confirmation, with an optional comment, drawn by the server for one action on one issue: one markup contract, flat in the design system's roles, with Cancel and a confirm button.

## Requirements

### Requirement: The confirm part
A confirm SHALL be a `dialog` element with the class `confirm`, holding a heading, a paragraph with the message, and one form holding, in order, the hidden fields the caller names, a labelled `textarea` named `comment` when the caller gives it a label, and a row of two buttons: Cancel, which closes the dialog without posting, and the confirm button, named by the caller. The form SHALL post to the action the caller names with the fields and the comment, and SHALL be boosted with the same attributes as the pick forms except that its target is the element the caller names, so with script a confirmed action updates the list in place. The part SHALL be drawn flat: a thin line outline, the view's background, no shadow and no transition, from the stylesheet's colour roles and not colour values, never in the alert colour, with a backdrop of the frame colour that dims the page. It SHALL follow the light and dark palettes with enough contrast, and its controls SHALL be at least 24 CSS pixels square to touch. Text, including what the caller gives for the heading, the message and the label, SHALL be set as text, never as markup. An inert confirm, drawn for a made-up issue, SHALL have its confirm button disabled and SHALL post nothing: its form SHALL have `method="dialog"`.

#### Scenario: One markup contract
- **WHEN** a confirm is rendered with a title, a message, a comment label, an action, hidden fields and a confirm label
- **THEN** it is a `dialog.confirm` with a heading, a message paragraph and one form that posts to the action, holds the hidden fields, a `textarea` named `comment` with its label, a Cancel button and the confirm button, and carries the pick forms' boosting attributes with the named target

#### Scenario: No comment field
- **WHEN** a confirm is rendered with no comment label
- **THEN** it holds no `textarea`

#### Scenario: Inert
- **WHEN** an inert confirm is rendered
- **THEN** its form has `method="dialog"` and no `action`, and its confirm button is disabled

#### Scenario: Text is text
- **WHEN** a confirm is rendered with a title, a message and a label that hold markup
- **THEN** each appears escaped

#### Scenario: Flat, in roles
- **WHEN** the stylesheet is read
- **THEN** the confirm rules declare no box shadow and no transition, name colours only through the stylesheet's roles, and never name the alert colour
