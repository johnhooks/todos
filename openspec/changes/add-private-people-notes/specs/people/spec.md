## MODIFIED Requirements

### Requirement: Creating a person
A person SHALL have a name that is a single non-empty line, trimmed, and unique among people ignoring case, for letters of any script. A name SHALL NOT be only digits when a person is created or renamed, since a number names a person by id. An email, a GitHub login, a Linear id, a Slack id, notes and private notes (both markdown) SHALL be optional.

#### Scenario: New person
- **WHEN** a person named `Sam Lee` is created with no other fields
- **THEN** it is stored with that name, no identities and empty notes

#### Scenario: Duplicate name
- **WHEN** a person named `sam lee` is created and `Sam Lee` exists
- **THEN** it fails with `person_exists` naming `name`

#### Scenario: Name of digits
- **WHEN** a person named `42` is created
- **THEN** it fails with `invalid` naming `name`

### Requirement: Reading people
The store SHALL return a person by id, and SHALL find a live or deleted person by their name ignoring case; a person it does not have SHALL fail with `person_not_found`. People SHALL be listed through a view (see `list-query`) with the fields `email`, `github`, `linear_id` and `slack_id` (`is` a value, or null for none), `created_at` and `updated_at` (`before`, `after`, `before_inc`, `after_inc` and `on` a date or time) and `deleted` (`is`, true or false). A value given for an identity SHALL be read as it is when written, so `@SamLee` finds the login `samlee`. The default filter SHALL be `deleted` `is` false. People SHALL be sortable by `name` (ignoring case), `created_at`, `updated_at` and `id`; the default sort SHALL be `name` `asc`. `search` SHALL match text anywhere in a person's name, email or notes, ignoring case in any script, and SHALL NOT match their private notes.

#### Scenario: Default list
- **WHEN** people `sam Lee`, `Alex Kim` and deleted `Jo Park` exist and people are listed with an empty view
- **THEN** `Alex Kim` and `sam Lee` are returned in that order, and the returned view holds the filter `deleted` `is` false and the sort `name` `asc`

#### Scenario: Find by an identity
- **WHEN** people are listed with `github` `is` `@SamLee` and the person with the login `samlee` exists
- **THEN** only that person is returned

#### Scenario: Search in notes
- **WHEN** people are listed with the search `quarterly` and a person's notes mention `Quarterly goals`
- **THEN** that person is returned

#### Scenario: Search leaves out private notes
- **WHEN** people are listed with the search `reorg` and a person's private notes mention `reorg` but nothing else of theirs does
- **THEN** that person is not returned

#### Scenario: Find by name
- **WHEN** person `Sam Lee` is deleted and a person is looked up by the name `SAM LEE`
- **THEN** the deleted person is returned

## ADDED Requirements

### Requirement: Private notes
A person SHALL have private notes beside their notes, for the owner alone. Notes SHALL be what any client may read about a person, an agent included; private notes SHALL be read and written only through the command line and the HTTP API, never through a tool that serves an agent. Private notes SHALL be set, changed and cleared as notes are, and every change to them SHALL be recorded in history as a change of the field `private_notes`.

#### Scenario: Both kinds of notes
- **WHEN** person `Sam Lee` is created with notes `Owns the billing service` and private notes `Ready for a lead role`
- **THEN** both are stored, each in its own field

#### Scenario: Clearing private notes
- **WHEN** a person with notes and private notes is updated with empty private notes
- **THEN** they have no private notes and keep their notes

#### Scenario: Private notes in history
- **WHEN** person 3 is given private notes
- **THEN** one changeset holds a `person_updated` change for person 3 recording `private_notes` from empty to the new text
