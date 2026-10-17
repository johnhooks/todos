import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId } from "../../shared/types";
import type { HistoryReader } from "../domain/contracts/history-reader";
import type { ChangeKind, ChangesetView, ChangeView, FieldDiffs } from "../types";

interface Row extends Record<string, SqlStorageValue> {
  changeset_id: number;
  at: string;
  op: string;
  via: string | null;
  reason: string | null;
  kind: string;
  issue_id: number | null;
  project_id: number | null;
  comment_id: number | null;
  related_id: number | null;
  fields: string;
}

export class SqliteHistoryReader implements HistoryReader {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  forIssue(id: IssueId): ChangesetView[] | null {
    if (this.#sql.one("SELECT 1 AS found FROM issues WHERE id = ?", id) === null) {
      return null;
    }
    // Changes concerning the issue, its comments, labels and links all carry
    // its issue_id; project changes carry project_id instead and are left out.
    const rows = this.#sql.all<Row>(
      `SELECT s.id AS changeset_id, s.at, s.op, s.via, s.reason,
              c.kind, c.issue_id, c.project_id, c.comment_id, c.related_id, c.fields
       FROM changes c JOIN changesets s ON s.id = c.changeset_id
       WHERE c.issue_id = ? AND c.project_id IS NULL
       ORDER BY s.at, s.id, c.id`,
      id,
    );
    const out: (ChangesetView & { changes: ChangeView[] })[] = [];
    for (const r of rows) {
      let set = out.at(-1);
      if (set?.id !== r.changeset_id) {
        set = { id: r.changeset_id, at: r.at, op: r.op, via: r.via, reason: r.reason, changes: [] };
        out.push(set);
      }
      set.changes.push({
        kind: r.kind as ChangeKind,
        issue_id: r.issue_id,
        project_id: r.project_id,
        comment_id: r.comment_id,
        related_id: r.related_id,
        fields: JSON.parse(r.fields) as FieldDiffs,
      });
    }
    return out;
  }
}
