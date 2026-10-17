import { listsDeleted } from "../../query/domain/lists-deleted";
import { dateOps, valueOps } from "../../query/domain/operators";
import type { ListSpec } from "../../query/types";
import { priorities } from "./priority";
import { issueStatuses } from "./status";

// issueList is what listing issues allows, as todo-store and
// issue-relations give it.
export const issueList: ListSpec = {
  fields: {
    status: { kind: "enum", values: issueStatuses, ops: valueOps },
    priority: { kind: "enum", values: priorities, ops: valueOps },
    project_id: { kind: "id", ops: valueOps, nullable: true },
    parent_id: { kind: "id", ops: valueOps, nullable: true },
    labels: { kind: "text", ops: ["isAny", "isAll", "isNone"] },
    person: { kind: "text", ops: ["is"] },
    link: { kind: "text", ops: ["is"] },
    due_on: { kind: "date", ops: dateOps, nullable: true },
    created_at: { kind: "datetime", ops: dateOps, nullable: true },
    updated_at: { kind: "datetime", ops: dateOps, nullable: true },
    closed_at: { kind: "datetime", ops: dateOps, nullable: true },
    snoozed: { kind: "bool", ops: ["is", "isAny"] },
    blocked: { kind: "bool", ops: ["is"] },
    deleted: { kind: "bool", ops: ["is"] },
  },
  sorts: ["priority", "due_on", "created_at", "updated_at", "closed_at", "title", "id"],
  defaultSort: { field: "priority", direction: "asc" },
  searchable: true,
  defaults: (view) =>
    listsDeleted(view)
      ? []
      : [
          { field: "status", operator: "isAny", value: ["open", "waiting"] },
          { field: "snoozed", operator: "is", value: false },
          { field: "deleted", operator: "is", value: false },
        ],
};
