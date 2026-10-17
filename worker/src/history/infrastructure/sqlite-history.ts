import type { Sql } from "../../shared/infrastructure/sql";
import type { Timestamp } from "../../shared/types";
import type { History } from "../domain/contracts/history";
import type { Change, CheckedMeta } from "../types";

export class SqliteHistory implements History {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  record(op: string, at: Timestamp, meta: CheckedMeta, changes: readonly Change[]): void {
    if (changes.length === 0) {
      return;
    }
    const changesetId = this.#sql.insert(
      "INSERT INTO changesets (at, op, via, reason) VALUES (?, ?, ?, ?) RETURNING id",
      at,
      op,
      meta.via,
      meta.reason,
    );
    for (const c of changes) {
      this.#sql.run(
        `INSERT INTO changes (changeset_id, kind, issue_id, project_id, comment_id, related_id, fields)
         VALUES (?, ?, ?, ?, ?, ?, ?)`,
        changesetId,
        c.kind,
        c.issueId ?? null,
        c.projectId ?? null,
        c.commentId ?? null,
        c.relatedId ?? null,
        JSON.stringify(c.fields ?? {}),
      );
    }
  }
}
