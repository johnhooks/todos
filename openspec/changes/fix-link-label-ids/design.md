## Context

Migration 0003 rebuilt issues, projects and comments with AUTOINCREMENT. Links and labels were left out because history stores their refs and names. The migration runner already rebuilds referenced tables on one connection with foreign keys disabled, checks foreign keys before commit and restores enforcement afterward.

## Goals / Non-Goals

**Goals:** stable automatically generated IDs on every table with an independent integer ID, preserving all existing data.

**Non-Goals:** adding a label deletion API, changing the composite assignment key, or reconstructing IDs removed before this upgrade.

## Decisions

- Add migration `0004_link_label_ids.sql`, rather than editing applied migrations. Rebuild each table with the same columns and constraints, copy IDs explicitly, rename, and recreate `links_ref`. Copying existing IDs seeds the new sequence.
- Keep `issue_labels` intact: its foreign keys still name `labels` after the rebuild. Test populated assignments and foreign-key enforcement.
- Test links through remove/add and issue purge/add. Test label deletion directly in the database because the store intentionally keeps unassigned labels.
- Update `add-issue-relations` to migration 0005 and preserve the expanded stable-ID requirement in its history delta so a later archive cannot remove it.

## Risks / Trade-offs

- Table rebuild could lose cached columns or constraints: compare all rows before and after upgrade, exercise uniqueness and foreign keys, and reopen the upgraded database.
- Historical deleted IDs are unknown: document that the guarantee starts with existing rows at upgrade and subsequent allocations.

## Migration Plan

Opening a version 3 database applies version 4 atomically. A failure rolls back the step. Older binaries refuse the newer schema; rollback requires a pre-upgrade backup, not decrementing the schema version.
