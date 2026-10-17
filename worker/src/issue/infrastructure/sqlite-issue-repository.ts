import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId } from "../../shared/types";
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
}
