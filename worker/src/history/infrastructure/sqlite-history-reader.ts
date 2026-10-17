import { pageOf } from "../../query/domain/page";
import { compileSql } from "../../query/infrastructure/compile-sql";
import type { AppliedView, Page } from "../../query/types";
import type { Sql } from "../../shared/infrastructure/sql";
import type { HistoryReader } from "../domain/contracts/history-reader";
import type { ChangeKind, ChangesetView, ChangeView, FieldDiffs } from "../types";
import { historyListSql } from "./history-list-sql";

const from = "FROM changes c JOIN changesets s ON s.id = c.changeset_id";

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

  list(view: AppliedView): Page<ChangesetView> {
    const c = compileSql(view, historyListSql);
    const where = c.where === "" ? "" : `WHERE ${c.where}`;
    const count = `SELECT count(DISTINCT s.id) AS n ${from} ${where}`;
    const total = this.#sql.one<{ n: number }>(count, ...c.args.bindFor(count))?.n ?? 0;
    if (c.skip) {
      return pageOf([], view, total);
    }
    // The page is chosen by changeset, then filled with its matching changes.
    const limit =
      c.limit > 0 ? ` LIMIT ${c.args.value(c.limit)} OFFSET ${c.args.value(c.offset)}` : "";
    const pageQuery = `SELECT s.id ${from} ${where} GROUP BY s.id ORDER BY ${c.orderBy}${limit}`;
    const ids = this.#sql
      .all<{ id: number }>(pageQuery, ...c.args.bindFor(pageQuery))
      .map((r) => r.id);
    if (ids.length === 0) {
      return pageOf([], view, total);
    }
    const changes = `SELECT s.id AS changeset_id, s.at, s.op, s.via, s.reason,
                            c.kind, c.issue_id, c.project_id, c.comment_id, c.related_id, c.fields
                     ${from}
                     WHERE s.id IN ${c.args.list(ids)}${c.where === "" ? "" : ` AND ${c.where}`}
                     ORDER BY c.id`;
    const sets = new Map<number, ChangesetView & { changes: ChangeView[] }>();
    for (const r of this.#sql.all<Row>(changes, ...c.args.bindFor(changes))) {
      let set = sets.get(r.changeset_id);
      if (set === undefined) {
        set = { id: r.changeset_id, at: r.at, op: r.op, via: r.via, reason: r.reason, changes: [] };
        sets.set(r.changeset_id, set);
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
    return pageOf(
      ids.flatMap((id) => sets.get(id) ?? []),
      view,
      total,
    );
  }
}
