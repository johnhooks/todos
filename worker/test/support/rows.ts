import type { Sql } from "../../src/shared/infrastructure/sql";

export function changesetCount(sql: Sql): number {
  return sql.one<{ n: number }>("SELECT count(*) AS n FROM changesets")?.n ?? 0;
}
