import type { ListSql } from "../../query/infrastructure/list-sql";
import { deletedField, searchIn } from "../../query/infrastructure/sql-clauses";

// projectListSql is the SQL half of projectList. projects.name is NOCASE, so
// sorting by it ignores ASCII case.
export const projectListSql: ListSql = {
  fields: {
    status: { column: "p.status" },
    target_on: { column: "p.target_on" },
    created_at: { column: "p.created_at" },
    updated_at: { column: "p.updated_at" },
    closed_at: { column: "p.closed_at" },
    deleted: deletedField("p"),
  },
  sorts: {
    target_on: { expr: "p.target_on", empty: "p.target_on IS NULL", then: ["p.name"] },
    name: { expr: "p.name" },
    created_at: { expr: "p.created_at" },
    updated_at: { expr: "p.updated_at" },
    closed_at: { expr: "p.closed_at", empty: "p.closed_at IS NULL" },
    id: { expr: "p.id" },
  },
  id: "p.id",
  search: searchIn(["p.name", "p.description"]),
};
