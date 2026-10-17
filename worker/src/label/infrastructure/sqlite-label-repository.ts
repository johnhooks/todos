import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId, LabelId } from "../../shared/types";
import type { LabelRepository } from "../domain/contracts/label-repository";
import type { Label } from "../types";

export class SqliteLabelRepository implements LabelRepository {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  // name has NOCASE collation, so = ignores ASCII case.
  findByName(name: string): Label | null {
    const row = this.#sql.one<{ id: number; name: string }>(
      "SELECT id, name FROM labels WHERE name = ?",
      name,
    );
    return row === null ? null : { id: row.id as LabelId, name: row.name };
  }

  create(name: string): Label {
    const id = this.#sql.insert("INSERT INTO labels (name) VALUES (?) RETURNING id", name);
    return { id: id as LabelId, name };
  }

  attach(issueId: IssueId, labelId: LabelId): boolean {
    return (
      this.#sql.run(
        "INSERT OR IGNORE INTO issue_labels (issue_id, label_id) VALUES (?, ?)",
        issueId,
        labelId,
      ) > 0
    );
  }

  detach(issueId: IssueId, labelId: LabelId): boolean {
    return (
      this.#sql.run(
        "DELETE FROM issue_labels WHERE issue_id = ? AND label_id = ?",
        issueId,
        labelId,
      ) > 0
    );
  }

  purgeIssues(issueIds: readonly IssueId[]): void {
    this.#sql.run(
      `DELETE FROM issue_labels WHERE issue_id IN (SELECT value FROM json_each(?))`,
      JSON.stringify(issueIds),
    );
  }
}
