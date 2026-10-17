import type { Sql } from "../../shared/infrastructure/sql";
import type { Timestamp } from "../../shared/types";
import type { History } from "../domain/contracts/history";
import type { Change, CheckedMeta, Erasure } from "../types";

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

  // A purged sub-tree of any size is one bound value.
  erase(target: Erasure): void {
    if ("issues" in target) {
      this.#sql.run(
        `DELETE FROM changes WHERE issue_id IN (SELECT value FROM json_each(?1))
                              OR related_id IN (SELECT value FROM json_each(?1))`,
        JSON.stringify(target.issues),
      );
    } else if ("comment" in target) {
      this.#sql.run("DELETE FROM changes WHERE comment_id = ?", target.comment);
    } else {
      this.#sql.run("DELETE FROM changes WHERE project_id = ?", target.project);
    }
  }

  pruneEmpty(): void {
    this.#sql.run(
      "DELETE FROM changesets WHERE NOT EXISTS (SELECT 1 FROM changes c WHERE c.changeset_id = changesets.id)",
    );
  }
}
