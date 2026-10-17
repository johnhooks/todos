import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId, ProjectId, Timestamp } from "../../shared/types";
import type { IssueRepository } from "../domain/contracts/issue-repository";
import { Issue } from "../domain/issue";
import { priorityNumber } from "../domain/priority";
import type { IssueData } from "../types";
import { type IssueRow, issueState } from "./rows";

export class SqliteIssueRepository implements IssueRepository {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  find(id: IssueId): Issue | null {
    const row = this.#sql.one<IssueRow>("SELECT * FROM issues WHERE id = ?", id);
    return row === null ? null : Issue.fromState(issueState(row));
  }

  add(d: IssueData): Issue {
    const id = this.#sql.insert(
      `INSERT INTO issues (parent_id, project_id, title, notes, status, priority, waiting_on, owed_to,
                           due_on, snoozed_until, source, created_at, updated_at, closed_at, deleted_at)
       VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
      d.parentId,
      d.projectId,
      d.title,
      d.notes,
      d.status,
      priorityNumber(d.priority),
      d.waitingOn,
      d.owedTo,
      d.dueOn,
      d.snoozedUntil,
      d.source,
      d.createdAt,
      d.updatedAt,
      d.closedAt,
      d.deletedAt,
    );
    return Issue.fromState({ ...d, id: id as IssueId });
  }

  save(i: Issue): void {
    this.#sql.run(
      `UPDATE issues SET parent_id = ?, project_id = ?, title = ?, notes = ?, status = ?, priority = ?,
                         waiting_on = ?, owed_to = ?, due_on = ?, snoozed_until = ?, source = ?,
                         updated_at = ?, closed_at = ?, deleted_at = ?
       WHERE id = ?`,
      i.parentId,
      i.projectId,
      i.title,
      i.notes,
      i.status,
      priorityNumber(i.priority),
      i.waitingOn,
      i.owedTo,
      i.dueOn,
      i.snoozedUntil,
      i.source,
      i.updatedAt,
      i.closedAt,
      i.deletedAt,
      i.id,
    );
  }

  subtree(root: IssueId): IssueId[] {
    return ids(
      this.#sql.all<{ id: number }>(
        `WITH RECURSIVE tree(id) AS (
           SELECT ?
           UNION
           SELECT i.id FROM issues i JOIN tree t ON i.parent_id = t.id
         )
         SELECT id FROM tree`,
        root,
      ),
    );
  }

  // Ids are bound as one JSON array, so a sub-tree of any size is one value.
  markDeleted(list: readonly IssueId[], at: Timestamp, root: IssueId): IssueId[] {
    return ids(
      this.#sql.all<{ id: number }>(
        `UPDATE issues SET deleted_at = ?, deleted_with = ?
         WHERE deleted_at IS NULL AND id IN (SELECT value FROM json_each(?)) RETURNING id`,
        at,
        root,
        JSON.stringify(list),
      ),
    );
  }

  // deleted_with names the delete an issue went with, so a sub-issue deleted
  // on its own before, even in the same second, stays deleted.
  markRestored(list: readonly IssueId[], root: IssueId): IssueId[] {
    const deletedWith =
      this.#sql.one<{ deleted_with: number | null }>(
        "SELECT deleted_with FROM issues WHERE id = ?",
        root,
      )?.deleted_with ?? null;
    return ids(
      this.#sql.all<{ id: number }>(
        `UPDATE issues SET deleted_at = NULL, deleted_with = NULL
         WHERE deleted_with = ? AND id IN (SELECT value FROM json_each(?)) RETURNING id`,
        deletedWith,
        JSON.stringify(list),
      ),
    );
  }

  clearProject(projectId: ProjectId, at: Timestamp): IssueId[] {
    return ids(
      this.#sql.all<{ id: number }>(
        "UPDATE issues SET project_id = NULL, updated_at = ? WHERE project_id = ? RETURNING id",
        at,
        projectId,
      ),
    );
  }

  // One statement, so parent_id holds at its end whatever the order.
  purge(list: readonly IssueId[]): void {
    this.#sql.run(
      "DELETE FROM issues WHERE id IN (SELECT value FROM json_each(?))",
      JSON.stringify(list),
    );
  }
}

function ids(rows: readonly { id: number }[]): IssueId[] {
  return rows.map((r) => r.id as IssueId).sort((a, b) => a - b);
}
