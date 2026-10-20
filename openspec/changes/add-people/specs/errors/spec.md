## MODIFIED Requirements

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
- `issue_stale`: the issue changed since the caller read it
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
