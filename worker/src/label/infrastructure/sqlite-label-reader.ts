import type { Sql } from "../../shared/infrastructure/sql";
import type { LabelReader } from "../domain/contracts/label-reader";
import type { LabelView } from "../types";

export class SqliteLabelReader implements LabelReader {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  // name has NOCASE collation, so the order ignores ASCII case. A label on no
  // open issue still lists, with 0.
  list(): LabelView[] {
    return this.#sql.all<LabelView & Record<string, SqlStorageValue>>(
      `SELECT l.name, count(i.id) AS open_issues FROM labels l
       LEFT JOIN issue_labels il ON il.label_id = l.id
       LEFT JOIN issues i ON i.id = il.issue_id AND i.status IN ('open', 'waiting')
                         AND i.deleted_at IS NULL
       GROUP BY l.id ORDER BY l.name`,
    );
  }
}
