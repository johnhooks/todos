## MODIFIED Requirements

### Requirement: Deleting a project
Deleting a project SHALL mark it deleted with the time of the change and SHALL NOT change its issues, which keep the project. Restoring it SHALL clear the mark. Purging SHALL permanently remove a deleted project and remove it from every issue that had it; the issues themselves SHALL remain. Deleting a deleted project SHALL fail with `project_deleted`, and restoring or purging one that is not deleted SHALL fail with `project_not_deleted`.

#### Scenario: Issues survive a delete
- **WHEN** project `Billing migration` with open issue 4 is deleted
- **THEN** issue 4 is still open and still in `Billing migration`

#### Scenario: Purging a project
- **WHEN** deleted project `Billing migration` with issue 4 is purged
- **THEN** the project no longer exists and issue 4 exists with no project

#### Scenario: Purging a live project
- **WHEN** a project that is not deleted is purged
- **THEN** the purge fails with `project_not_deleted` and the project is unchanged

### Requirement: Deleted projects
A deleted project SHALL be left out of project listings unless the view filters on `deleted`. A view with `deleted` `is` true SHALL have no default filters, so every deleted project is listed whatever its status. Getting a deleted project by id SHALL return it with its deleted time. Updating a deleted project SHALL fail with `project_deleted`, and so SHALL putting an issue in it, naming `project_id`. A deleted project SHALL keep its name, so creating a project with the same name ignoring case SHALL fail with `project_exists`, naming `name`, until it is purged.

#### Scenario: Hidden from the list
- **WHEN** active project `Billing migration` is deleted and projects are listed with an empty view
- **THEN** it is not returned

#### Scenario: Listing deleted projects
- **WHEN** active project `Billing migration` and done project `Release` are deleted, and projects are listed with `deleted` `is` true
- **THEN** both are returned, and no live project is

#### Scenario: Moving an issue into a deleted project
- **WHEN** issue 7 is put in deleted project `Billing migration`
- **THEN** the change fails with `project_deleted` naming `project_id`, and issue 7 is unchanged

#### Scenario: Name held by a deleted project
- **WHEN** project `Billing migration` is deleted and a project named `billing migration` is created
- **THEN** it fails with `project_exists` naming `name`
