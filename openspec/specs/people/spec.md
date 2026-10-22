# people Specification

## Purpose

People are the ones issues wait on or are owed to, kept as records so one person is known by the same name in the list and by their emails, GitHub logins, Linear ids and Slack ids in the services the work lives in, with private notes kept on them.

## Requirements

### Requirement: Creating a person
A person SHALL have a name that is a single non-empty line, trimmed, and unique among people ignoring case, for letters of any script. A name SHALL NOT be only digits when a person is created or renamed, since a number names a person by id. Any number of emails, GitHub logins, Linear ids and Slack ids, notes and private notes (both markdown) SHALL be optional.

#### Scenario: New person
- **WHEN** a person named `Sam Lee` is created with no other fields
- **THEN** it is stored with that name, no identities and empty notes

#### Scenario: Duplicate name
- **WHEN** a person named `sam lee` is created and `Sam Lee` exists
- **THEN** it fails with `person_exists` naming `name`

#### Scenario: Name of digits
- **WHEN** a person named `42` is created
- **THEN** it fails with `invalid` naming `name`

### Requirement: Identities
A person's emails, GitHub logins, Linear ids and Slack ids SHALL each be a list for that service, given and replaced as a whole. Each value SHALL be unique among people, deleted people included, so each value names one person in its service. A value given twice in one list, as the service matches it, SHALL count once, keeping the spelling given first. Each list SHALL be returned in order of its values ignoring case, and as an empty list when the person has none. An email SHALL be one line with exactly one `@`, text on both sides of it and no whitespace, and SHALL match ignoring case. A GitHub login SHALL be 1 to 39 letters, digits and single hyphens, neither starting nor ending with a hyphen; a leading `@` SHALL be dropped; it SHALL match ignoring case. A Linear id SHALL be a UUID and SHALL be stored in lowercase. A Slack id SHALL be `U` or `W` followed by letters and digits, and SHALL be stored in capitals. A value that breaks these rules SHALL fail with `invalid`, naming its field: `email`, `github`, `linear_id` or `slack_id`. A value another person already holds SHALL fail with `person_exists`, naming its field. In either case nothing SHALL change.

#### Scenario: Email held by another person
- **WHEN** a person is created with the email `SAM@example.com` and another person has `sam@example.com`
- **THEN** it fails with `person_exists` naming `email`

#### Scenario: GitHub login written with an at sign
- **WHEN** a person is created with the GitHub login `@samlee`
- **THEN** it is stored as `samlee`

#### Scenario: Not a Linear id
- **WHEN** a person is created with the Linear id `abc`
- **THEN** it fails with `invalid` naming `linear_id`

#### Scenario: Slack id in lower case
- **WHEN** a person is created with the Slack id `u0123abcd`
- **THEN** it is stored as `U0123ABCD`

#### Scenario: Two emails
- **WHEN** a person is created with the emails `sam@example.com` and `sam@home.example`
- **THEN** they hold both, `sam@example.com` first

#### Scenario: One login given twice
- **WHEN** a person is created with the GitHub logins `SamLee` and `@samlee`
- **THEN** they hold the one login `SamLee`

### Requirement: Updating a person
An update SHALL change only the fields it names, apply the same rules as creating, and set the updated timestamp. An empty value SHALL clear the notes or the private notes, and an empty list a service's identities. An update that changes nothing SHALL write nothing.

#### Scenario: Clearing an identity
- **WHEN** a person with the GitHub login `samlee` and the email `sam@example.com` is updated with an empty list of GitHub logins
- **THEN** they have no GitHub login and keep the email

#### Scenario: Renaming to a name in use
- **WHEN** a person is renamed to the name of another person, ignoring case
- **THEN** it fails with `person_exists` naming `name`, and the person is unchanged

#### Scenario: Adding a second email
- **WHEN** a person with the email `sam@example.com` is updated with the emails `sam@example.com` and `sam@home.example`
- **THEN** they hold both emails, and their other identities are unchanged

#### Scenario: Respelling an email
- **WHEN** a person with the email `sam@example.com` is updated with the email `Sam@Example.com`
- **THEN** they hold the one email `Sam@Example.com`

### Requirement: Reading people
The store SHALL return a person by id, and SHALL find a live or deleted person by their name ignoring case; a person it does not have SHALL fail with `person_not_found`. People SHALL be listed through a view (see `list-query`) with the fields `email`, `github`, `linear_id` and `slack_id` (`is` a value, matching the person who holds it among theirs, or null, matching people with none for that service), `created_at` and `updated_at` (`before`, `after`, `before_inc`, `after_inc` and `on` a date or time) and `deleted` (`is`, true or false). A value given for an identity SHALL be read as it is when written, so `@SamLee` finds the login `samlee`. The default filter SHALL be `deleted` `is` false. People SHALL be sortable by `name` (ignoring case), `created_at`, `updated_at` and `id`; the default sort SHALL be `name` `asc`. `search` SHALL match text anywhere in a person's name, any of their emails or their notes, ignoring case in any script, and SHALL NOT match their private notes.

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

#### Scenario: Find by a second email
- **WHEN** person `Sam Lee` holds `sam@example.com` and `sam@home.example`, and people are listed with `email` `is` `SAM@home.example`
- **THEN** only `Sam Lee` is returned

#### Scenario: No identity in a service
- **WHEN** `Sam Lee` has a Slack id, `Alex Kim` has none, and people are listed with `slack_id` `is` null
- **THEN** only `Alex Kim` is returned

### Requirement: Deleting a person
Deleting a person SHALL mark them deleted with the time of the change, and SHALL leave them on the issues they are on; restoring them SHALL clear the mark. Purging SHALL permanently remove a deleted person and take them off every issue, live or deleted: an issue owed to them SHALL no longer be, and an issue waiting on them SHALL no longer wait on them and SHALL become `open` when no one is left for it to wait on. The issues themselves SHALL remain. Deleting or updating a deleted person SHALL fail with `person_deleted`, and restoring or purging one who is not deleted SHALL fail with `person_not_deleted`.

#### Scenario: Purging a person
- **WHEN** deleted person `Sam Lee` is purged
- **THEN** no person has that id, and a person named `Sam Lee` can be created

#### Scenario: Purging a live person
- **WHEN** a person who is not deleted is purged
- **THEN** the purge fails with `person_not_deleted` and the person is unchanged

#### Scenario: Purging a person on issues
- **WHEN** deleted person 3 is purged, waiting issue 4 waits on person 3 alone, waiting issue 5 waits on persons 3 and 6, and issue 7 is owed to person 3
- **THEN** issue 4 is `open` and waits on no one, issue 5 is still `waiting` on person 6 alone, issue 7 is owed to no one, and all three issues still exist

### Requirement: Deleted people
A deleted person SHALL be left out of listings unless the view filters on `deleted`. Getting a deleted person by id SHALL return them with their deleted time. A deleted person SHALL keep their name and identities, so creating or renaming another person to the same name ignoring case, or giving another person one of their identities, SHALL fail with `person_exists`, naming the field, until they are purged.

#### Scenario: Hidden from the list
- **WHEN** person `Sam Lee` is deleted and people are listed with an empty view
- **THEN** they are not returned, and listing with `deleted` `is` true returns them

#### Scenario: Identity held by a deleted person
- **WHEN** person `Sam Lee` with the Slack id `U0123ABCD` is deleted and another person is given `U0123ABCD`
- **THEN** it fails with `person_exists` naming `slack_id`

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

### Requirement: Updating a person from the version read
An update SHALL accept the updated timestamp of the person as the caller read it. When given, and the person's updated timestamp differs from it, compared as instants to the second, the update SHALL be rejected as `person_stale` naming `if_updated_at`, before anything changes, and SHALL record no history. An update without it SHALL behave as before.

#### Scenario: Person changed since it was read
- **WHEN** a person is read, their notes are then edited, and they are updated with the updated timestamp first read
- **THEN** the update is rejected as `person_stale` naming `if_updated_at`, their fields keep the edit, and no changeset is recorded for the update

#### Scenario: Person unchanged since it was read
- **WHEN** a person is updated with their current updated timestamp written in another offset
- **THEN** the update applies
