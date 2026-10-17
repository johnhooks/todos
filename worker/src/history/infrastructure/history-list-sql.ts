import type { ListSql } from "../../query/infrastructure/list-sql";

// historyListSql is the SQL half of historyList, over changes joined to their
// changesets. Changesets in one second keep the order they were written in,
// by id.
export const historyListSql: ListSql = {
  fields: {
    issue_id: { column: "c.issue_id" },
    project_id: { column: "c.project_id" },
    at: { column: "s.at" },
  },
  sorts: { at: { expr: "s.at" } },
  id: "s.id",
};
