import { pageOf } from "../../query/domain/page";
import { compileSql } from "../../query/infrastructure/compile-sql";
import type { AppliedView, Page } from "../../query/types";
import type { Sql } from "../../shared/infrastructure/sql";
import type { ProjectId } from "../../shared/types";
import type { ProjectReader } from "../domain/contracts/project-reader";
import type { ProjectView } from "../types";
import { projectListSql } from "./project-list-sql";

// The issue counts come from one pass over the project's live issues.
const select = `
  SELECT p.id, p.name, p.description, p.status, p.target_on,
         (SELECT json_array(coalesce(sum(i.status IN ('open', 'waiting')), 0),
                            coalesce(sum(i.status IN ('done', 'dropped')), 0))
            FROM issues i WHERE i.project_id = p.id AND i.deleted_at IS NULL) AS counts,
         p.created_at, p.updated_at, p.closed_at, p.deleted_at
  FROM projects p`;

type ViewRow = Omit<ProjectView, "open_issues" | "closed_issues"> & { counts: string } & Record<
    string,
    SqlStorageValue
  >;

function toView(r: ViewRow): ProjectView {
  const { counts, ...rest } = r;
  const [open, closed] = JSON.parse(counts) as [number, number];
  return { ...rest, open_issues: open, closed_issues: closed };
}

export class SqliteProjectReader implements ProjectReader {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  get(id: ProjectId): ProjectView | null {
    const row = this.#sql.one<ViewRow>(`${select} WHERE p.id = ?`, id);
    return row === null ? null : toView(row);
  }

  // name has NOCASE collation, so = ignores ASCII case.
  byName(name: string): ProjectView | null {
    const row = this.#sql.one<ViewRow>(`${select} WHERE p.name = ?`, name);
    return row === null ? null : toView(row);
  }

  list(view: AppliedView): Page<ProjectView> {
    const c = compileSql(view, projectListSql);
    const where = c.where === "" ? "" : `WHERE ${c.where}`;
    const count = `SELECT count(*) AS n FROM projects p ${where}`;
    const total = this.#sql.one<{ n: number }>(count, ...c.args.bindFor(count))?.n ?? 0;
    if (c.skip) {
      return pageOf([], view, total);
    }
    const limit =
      c.limit > 0 ? ` LIMIT ${c.args.value(c.limit)} OFFSET ${c.args.value(c.offset)}` : "";
    const page = `${select} ${where} ORDER BY ${c.orderBy}${limit}`;
    return pageOf(this.#sql.all<ViewRow>(page, ...c.args.bindFor(page)).map(toView), view, total);
  }
}
