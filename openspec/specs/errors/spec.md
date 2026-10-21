# errors Specification

## Purpose

Error codes let a program tell what went wrong with an operation, whichever way it reached the list: the command line, the HTTP API or MCP. This capability defines the form of a code, the domains, every code and when each one is used.

## Requirements

### Requirement: Code form
Every failed operation SHALL report exactly one code from this capability, and the same failure SHALL report the same code from every entry point. A code SHALL be a general code, or a domain followed by `_` and a kind. The domains SHALL be `issue`, `project`, `person`, `comment`, `label`, `link` and `relation`. No general code SHALL begin with a domain followed by `_`, so a code is about a domain exactly when it begins with one. The code SHALL be enough to tell one failure from another; the message SHALL explain it to a person and SHALL NOT need to be read by a program.

#### Scenario: Domain code
- **WHEN** issue 99 is read and does not exist
- **THEN** the code is `issue_not_found`, whose domain is `issue` and whose kind is `not_found`

#### Scenario: General code
- **WHEN** a path the server does not have is requested
- **THEN** the code is `not_found`, which begins with no domain

#### Scenario: Same code from every entry point
- **WHEN** issue 99 does not exist and it is read with `todos show 99 --json`, `GET /api/issues/99` and `get_todo`
- **THEN** each reports `issue_not_found`

### Requirement: General codes
A general code SHALL be about the call or the program rather than a stored record. The general codes SHALL be:

- `invalid`: an input breaks a rule, or the request is malformed; `field` names the input
- `not_found`: the server has no such path
- `forbidden`: the request's host or origin is not allowed
- `method_not_allowed`: the path does not take that method
- `too_large`: the request body is over the limit
- `usage`: a command was called wrong
- `address_in_use`: the address `todos serve` was given is taken
- `upgrade_needed`: the database was written by a newer version of todos
- `internal`: anything unexpected; its message is generic and its cause is logged

#### Scenario: Address taken
- **WHEN** `todos serve` is run on an address another process is listening on
- **THEN** it fails with `address_in_use` and a message naming the address, and exits 1

#### Scenario: Newer database
- **WHEN** a command opens a database whose schema is newer than this todos knows
- **THEN** it fails with `upgrade_needed` and a message naming both versions, and does not point at the log

### Requirement: Domain codes
A domain code SHALL say what is wrong with a record of its domain, judged against what is stored. The domain codes SHALL be:

- `issue_not_found`, `project_not_found`, `person_not_found`, `comment_not_found`, `label_not_found`: the record does not exist
- `link_not_found`: the issue has no link matching the one named
- `relation_not_found`: the two issues are not related
- `issue_deleted`, `project_deleted`, `person_deleted`: the record is deleted, so it cannot be changed or deleted again; a deleted issue or project also cannot be a parent or a project, or take comments, links, labels or relations
- `comment_deleted`: the comment is already deleted
- `issue_not_deleted`, `project_not_deleted`, `person_not_deleted`, `comment_not_deleted`: the record is not deleted, so it cannot be restored or purged
- `project_exists`: another project, live or deleted, holds the name
- `person_exists`: another person, live or deleted, holds the name or the identity; `field` says which
- `link_exists`: the issue already links to the ref
- `relation_exists`: the two issues are already related, or the issue is already a duplicate of another
- `issue_stale`, `person_stale`: the record changed since the caller read it
- `issue_cycle`: the parent would make the issue its own ancestor
- `relation_cycle`: the blocking relation would make an issue block itself
- `relation_chain`: the duplicate would chain, because the original is itself a duplicate or the issue has duplicates of its own

#### Scenario: Comment on a deleted issue
- **WHEN** a comment is added to deleted issue 4
- **THEN** it fails with `issue_deleted`

#### Scenario: Link the issue lacks
- **WHEN** `ABC-123` is removed from issue 4, which does not link to it
- **THEN** it fails with `link_not_found`

#### Scenario: Link on a missing issue
- **WHEN** `ABC-123` is removed from issue 99, which does not exist
- **THEN** it fails with `issue_not_found`

#### Scenario: Restoring a live comment
- **WHEN** a comment that is not deleted is restored
- **THEN** it fails with `comment_not_deleted`

#### Scenario: Name held by a deleted project
- **WHEN** project `Billing` is deleted and a project named `billing` is created
- **THEN** it fails with `project_exists` naming `name`

#### Scenario: Duplicate of a duplicate
- **WHEN** issue 4 is a duplicate of 7, and issue 9 is then marked a duplicate of 4
- **THEN** it fails with `relation_chain` and a message naming issue 7

### Requirement: Input or stored state
A failure decided by the request alone SHALL be `invalid`. A failure decided by what is stored SHALL be a domain code. When a field of the request names the record at fault, such as an issue's `parent_id` or `project_id`, the error SHALL name that field, whatever its code.

#### Scenario: Own parent
- **WHEN** issue 4 is given parent 4
- **THEN** it fails with `invalid` naming `parent_id`

#### Scenario: Parent loop
- **WHEN** issue 4 has sub-issue 5 and issue 4 is given parent 5
- **THEN** it fails with `issue_cycle` naming `parent_id`

#### Scenario: Missing parent
- **WHEN** an issue is added with parent 99, which does not exist
- **THEN** it fails with `issue_not_found` naming `parent_id`, and nothing is stored

#### Scenario: Missing project
- **WHEN** an issue is put in project 99, which does not exist
- **THEN** it fails with `project_not_found` naming `project_id`

#### Scenario: Same ref twice in one add
- **WHEN** an issue is added with `https://github.com/acme/repo/pull/12` and `acme/repo#12`
- **THEN** it fails with `invalid` naming `url`, and nothing is stored

#### Scenario: Ref the issue already has
- **WHEN** issue 4 links to `acme/repo#12` and `https://github.com/acme/repo/pull/12` is added to it
- **THEN** it fails with `link_exists` naming `url`
