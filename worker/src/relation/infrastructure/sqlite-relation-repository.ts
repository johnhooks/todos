import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId, Timestamp } from "../../shared/types";
import type { RelationRepository } from "../domain/contracts/relation-repository";
import { Relation } from "../domain/relation";
import type { StoredKind } from "../types";

export class SqliteRelationRepository implements RelationRepository {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  between(a: IssueId, b: IssueId): Relation | null {
    const row = this.#sql.one<{ issue_id: number; related_id: number; kind: StoredKind }>(
      `SELECT issue_id, related_id, kind FROM issue_relations
       WHERE (issue_id = ? AND related_id = ?) OR (issue_id = ? AND related_id = ?)`,
      a,
      b,
      b,
      a,
    );
    return row === null
      ? null
      : Relation.stored(row.issue_id as IssueId, row.related_id as IssueId, row.kind);
  }

  duplicateOf(id: IssueId): IssueId | null {
    const row = this.#sql.one<{ related_id: number }>(
      "SELECT related_id FROM issue_relations WHERE issue_id = ? AND kind = 'duplicate'",
      id,
    );
    return row === null ? null : (row.related_id as IssueId);
  }

  hasDuplicates(id: IssueId): boolean {
    return (
      this.#sql.one(
        "SELECT 1 FROM issue_relations WHERE related_id = ? AND kind = 'duplicate' LIMIT 1",
        id,
      ) !== null
    );
  }

  // UNION, not UNION ALL, so a loop left by an older version still ends.
  reaches(from: IssueId, to: IssueId): boolean {
    return (
      this.#sql.one(
        `WITH RECURSIVE reach(id) AS (
           SELECT ?
           UNION
           SELECT r.related_id FROM issue_relations r JOIN reach ON r.issue_id = reach.id
           WHERE r.kind = 'blocks'
         )
         SELECT 1 FROM reach WHERE id = ?`,
        from,
        to,
      ) !== null
    );
  }

  add(relation: Relation, at: Timestamp): void {
    this.#sql.run(
      "INSERT INTO issue_relations (issue_id, related_id, kind, created_at) VALUES (?, ?, ?, ?)",
      relation.from,
      relation.to,
      relation.kind,
      at,
    );
  }

  remove(relation: Relation): void {
    this.#sql.run(
      "DELETE FROM issue_relations WHERE issue_id = ? AND related_id = ?",
      relation.from,
      relation.to,
    );
  }

  purgeIssues(issueIds: readonly IssueId[]): void {
    this.#sql.run(
      `DELETE FROM issue_relations WHERE issue_id IN (SELECT value FROM json_each(?1))
                                OR related_id IN (SELECT value FROM json_each(?1))`,
      JSON.stringify(issueIds),
    );
  }
}
