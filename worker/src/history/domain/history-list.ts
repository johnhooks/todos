import type { ListSpec } from "../../query/types";

// historyList is how history is read, as the history spec gives it: by issue,
// by project and by time, oldest first, with no search.
export const historyList: ListSpec = {
  fields: {
    issue_id: { kind: "id", ops: ["is"] },
    project_id: { kind: "id", ops: ["is"] },
    at: { kind: "datetime", ops: ["before", "after", "beforeInc", "afterInc", "on"] },
  },
  sorts: ["at"],
  defaultSort: { field: "at", direction: "asc" },
  searchable: false,
  defaults: () => [],
};
