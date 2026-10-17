import type { Sql } from "../../src/shared/infrastructure/sql";

// Stand-ins for the delete use cases, which are not ported yet.
export function markIssueDeleted(sql: Sql, id: number, at = "2026-10-14T12:00:00Z"): void {
  sql.run("UPDATE issues SET deleted_at = ? WHERE id = ?", at, id);
}

export function markProjectDeleted(sql: Sql, id: number, at = "2026-10-14T12:00:00Z"): void {
  sql.run("UPDATE projects SET deleted_at = ? WHERE id = ?", at, id);
}

export function markCommentDeleted(sql: Sql, id: number, at = "2026-10-14T12:00:00Z"): void {
  sql.run("UPDATE comments SET deleted_at = ? WHERE id = ?", at, id);
}

export function changesetCount(sql: Sql): number {
  return sql.one<{ n: number }>("SELECT count(*) AS n FROM changesets")?.n ?? 0;
}
