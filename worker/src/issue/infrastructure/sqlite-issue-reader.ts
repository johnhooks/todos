import { pageOf } from "../../query/domain/page";
import { compileSql } from "../../query/infrastructure/compile-sql";
import type { AppliedView, Page } from "../../query/types";
import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId } from "../../shared/types";
import type { IssueReader } from "../domain/contracts/issue-reader";
import type { CommentView, IssueDetailView, IssueSummaryView } from "../types";
import { issueListSql } from "./issue-list-sql";
import { type IssueRow, issueState } from "./rows";

interface SummaryRow extends IssueRow {
  project: string | null;
  labels: string;
  sub_issue_count: number;
  sub_issue_closed_count: number;
}

// Counts and labels leave out deleted sub-issues, as every count does.
const summary = `
  SELECT i.*, p.name AS project,
    (SELECT json_group_array(name) FROM (
       SELECT l.name FROM issue_labels il JOIN labels l ON l.id = il.label_id
       WHERE il.issue_id = i.id ORDER BY l.name)) AS labels,
    (SELECT count(*) FROM issues c
       WHERE c.parent_id = i.id AND c.deleted_at IS NULL) AS sub_issue_count,
    (SELECT count(*) FROM issues c
       WHERE c.parent_id = i.id AND c.deleted_at IS NULL AND c.status IN ('done', 'dropped')) AS sub_issue_closed_count
  FROM issues i LEFT JOIN projects p ON p.id = i.project_id`;

// The default order: urgent first and no priority last, then dated before
// undated, then oldest first.
const defaultOrder = `
  ORDER BY CASE i.priority WHEN 0 THEN 5 ELSE i.priority END, i.due_on IS NULL, i.due_on, i.created_at, i.id`;

export class SqliteIssueReader implements IssueReader {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  get(id: IssueId): IssueDetailView | null {
    const row = this.#sql.one<SummaryRow>(`${summary} WHERE i.id = ?`, id);
    if (row === null) {
      return null;
    }
    const issue = toSummary(row);
    const parent =
      issue.parent_id === null
        ? null
        : this.#sql.one<SummaryRow>(`${summary} WHERE i.id = ?`, issue.parent_id);
    // A live issue leaves out its deleted sub-issues; a deleted one shows them,
    // since they went with it.
    const subs = this.#sql.all<SummaryRow>(
      `${summary} WHERE i.parent_id = ? AND (i.deleted_at IS NULL OR ? IS NOT NULL) ${defaultOrder}`,
      id,
      issue.deleted_at,
    );
    const comments = this.#sql.all<CommentView & Record<string, SqlStorageValue>>(
      "SELECT id, body, created_at FROM comments WHERE issue_id = ? AND deleted_at IS NULL ORDER BY created_at, id",
      id,
    );
    return {
      ...issue,
      notes: row.notes,
      parent: parent === null ? null : toSummary(parent),
      sub_issues: subs.map(toSummary),
      comments,
    };
  }

  list(view: AppliedView, today: string): Page<IssueSummaryView> {
    const c = compileSql(view, issueListSql(today));
    const where = c.where === "" ? "" : `WHERE ${c.where}`;
    const count = `SELECT count(*) AS n FROM issues i ${where}`;
    const total = this.#sql.one<{ n: number }>(count, ...c.args.bindFor(count))?.n ?? 0;
    if (c.skip) {
      return pageOf([], view, total);
    }
    const limit =
      c.limit > 0 ? ` LIMIT ${c.args.value(c.limit)} OFFSET ${c.args.value(c.offset)}` : "";
    const page = `${summary} ${where} ORDER BY ${c.orderBy}${limit}`;
    const rows = this.#sql.all<SummaryRow>(page, ...c.args.bindFor(page));
    return pageOf(rows.map(toSummary), view, total);
  }
}

function toSummary(r: SummaryRow): IssueSummaryView {
  const s = issueState(r);
  return {
    id: s.id,
    parent_id: s.parentId,
    project_id: s.projectId,
    project: r.project,
    title: s.title,
    status: s.status,
    priority: s.priority,
    waiting_on: s.waitingOn,
    owed_to: s.owedTo,
    due_on: s.dueOn,
    snoozed_until: s.snoozedUntil,
    source: s.source,
    labels: JSON.parse(r.labels) as string[],
    sub_issue_count: r.sub_issue_count,
    sub_issue_closed_count: r.sub_issue_closed_count,
    created_at: s.createdAt,
    updated_at: s.updatedAt,
    closed_at: s.closedAt,
    deleted_at: s.deletedAt,
  };
}
