import { pageOf, pageOffset } from "../../shared/domain/page";
import type { Sql, SqlValue } from "../../shared/infrastructure/sql";
import type { Page, ProjectId } from "../../shared/types";
import type { ProjectReader } from "../domain/contracts/project-reader";
import type { ProjectListQuery, ProjectView } from "../types";

const select = `
  SELECT p.id, p.name, p.description, p.status, p.target_on,
         (SELECT count(*) FROM issues i WHERE i.project_id = p.id AND i.deleted_at IS NULL
            AND i.status IN ('open', 'waiting')) AS open_issues,
         (SELECT count(*) FROM issues i WHERE i.project_id = p.id AND i.deleted_at IS NULL
            AND i.status IN ('done', 'dropped')) AS closed_issues,
         p.created_at, p.updated_at, p.closed_at, p.deleted_at
  FROM projects p`;

type ViewRow = ProjectView & Record<string, SqlStorageValue>;

export class SqliteProjectReader implements ProjectReader {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  get(id: ProjectId): ProjectView | null {
    return this.#sql.one<ViewRow>(`${select} WHERE p.id = ?`, id);
  }

  list(q: ProjectListQuery): Page<ProjectView> {
    const where = ["p.deleted_at IS NULL"];
    const args: SqlValue[] = [];
    if (q.statuses.length > 0) {
      where.push(`p.status IN (${q.statuses.map(() => "?").join(", ")})`);
      args.push(...q.statuses);
    }
    const clause = `WHERE ${where.join(" AND ")}`;
    const total =
      this.#sql.one<{ n: number }>(`SELECT count(*) AS n FROM projects p ${clause}`, ...args)?.n ??
      0;
    const { perPage } = q.paging;
    const offset = pageOffset(q.paging, total);
    const limit = perPage === 0 ? "" : ` LIMIT ${perPage} OFFSET ${offset ?? 0}`;
    // Undated projects last, then by name.
    const rows =
      offset === null
        ? []
        : this.#sql.all<ViewRow>(
            `${select} ${clause} ORDER BY p.target_on IS NULL, p.target_on, p.name, p.id${limit}`,
            ...args,
          );
    return pageOf(rows, q.paging, total);
  }
}
