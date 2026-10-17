import type { HomeDir, LinkView } from "../../link/types";
import { pageOf } from "../../query/domain/page";
import { compileSql, orderBy } from "../../query/infrastructure/compile-sql";
import type { AppliedView, Page } from "../../query/types";
import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId } from "../../shared/types";
import type { IssueReader } from "../domain/contracts/issue-reader";
import { Relation, sideOrder } from "../../relation/domain/relation";
import type { RelationView, StoredKind } from "../../relation/types";
import type { CommentView, IssueDetailView, IssueStatus, IssueSummaryView } from "../types";
import { blockers, issueListSql, issueSorts } from "./issue-list-sql";
import { type IssueRow, issueState } from "./rows";

interface SummaryRow extends IssueRow {
  project: string | null;
  labels: string;
  blocked_by: string;
  // [total, closed], from one pass over the sub-issues.
  sub_counts: string;
}

// Counts and labels leave out deleted sub-issues, as every count does.
const summary = `
  SELECT i.*, p.name AS project,
    (SELECT json_group_array(name) FROM (
       SELECT l.name FROM issue_labels il JOIN labels l ON l.id = il.label_id
       WHERE il.issue_id = i.id ORDER BY l.name)) AS labels,
    (SELECT json_group_array(issue_id) FROM (${blockers} ORDER BY r.issue_id)) AS blocked_by,
    (SELECT json_array(count(*), coalesce(sum(c.status IN ('done', 'dropped')), 0)) FROM issues c
       WHERE c.parent_id = i.id AND c.deleted_at IS NULL) AS sub_counts
  FROM issues i LEFT JOIN projects p ON p.id = i.project_id`;

const subIssueOrder = `ORDER BY ${orderBy(issueSorts.priority, "asc", "i.id")}`;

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
      `${summary} WHERE i.parent_id = ? AND (i.deleted_at IS NULL OR ? IS NOT NULL) ${subIssueOrder}`,
      id,
      issue.deleted_at,
    );
    const links = this.#sql.all<LinkView & Record<string, SqlStorageValue>>(
      `SELECT id, kind, ref, url, title, state, detail, checked_at, created_at
       FROM links WHERE issue_id = ? ORDER BY id`,
      id,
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
      links,
      relations: this.#relations(id),
      comments,
    };
  }

  // #relations are id's relations from its own side, leaving out deleted
  // issues, in side order and then by the other issue's id.
  #relations(id: IssueId): RelationView[] {
    const rows = this.#sql.all<{
      issue_id: number;
      related_id: number;
      kind: StoredKind;
      title: string;
      status: IssueStatus;
    }>(
      `SELECT r.issue_id, r.related_id, r.kind, o.title, o.status
       FROM issue_relations r
       JOIN issues o ON o.id = CASE WHEN r.issue_id = ? THEN r.related_id ELSE r.issue_id END
       WHERE (r.issue_id = ? OR r.related_id = ?) AND o.deleted_at IS NULL`,
      id,
      id,
      id,
    );
    return rows
      .map((r) => {
        const rel = Relation.stored(r.issue_id as IssueId, r.related_id as IssueId, r.kind);
        return { kind: rel.side(id), issue_id: rel.other(id), title: r.title, status: r.status };
      })
      .sort(
        (a, b) => sideOrder.indexOf(a.kind) - sideOrder.indexOf(b.kind) || a.issue_id - b.issue_id,
      );
  }

  list(view: AppliedView, today: string, home: HomeDir): Page<IssueSummaryView> {
    const c = compileSql(view, issueListSql(today, home));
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
  const [total, closed] = JSON.parse(r.sub_counts) as [number, number];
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
    blocked_by: JSON.parse(r.blocked_by) as number[],
    sub_issue_count: total,
    sub_issue_closed_count: closed,
    created_at: s.createdAt,
    updated_at: s.updatedAt,
    closed_at: s.closedAt,
    deleted_at: s.deletedAt,
  };
}
