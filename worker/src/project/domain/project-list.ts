import { listsDeleted } from "../../query/domain/lists-deleted";
import { dateOps, valueOps } from "../../query/domain/operators";
import type { ListSpec } from "../../query/types";
import { projectStatuses } from "./project-status";

// projectList is what listing projects allows, as the projects spec gives it.
export const projectList: ListSpec = {
  fields: {
    status: { kind: "enum", values: projectStatuses, ops: valueOps },
    target_on: { kind: "date", ops: dateOps, nullable: true },
    created_at: { kind: "datetime", ops: dateOps, nullable: true },
    updated_at: { kind: "datetime", ops: dateOps, nullable: true },
    closed_at: { kind: "datetime", ops: dateOps, nullable: true },
    deleted: { kind: "bool", ops: ["is"] },
  },
  sorts: ["target_on", "name", "created_at", "updated_at", "closed_at", "id"],
  defaultSort: { field: "target_on", direction: "asc" },
  searchable: true,
  defaults: (view) =>
    listsDeleted(view)
      ? []
      : [
          { field: "status", operator: "isAny", value: ["active", "paused"] },
          { field: "deleted", operator: "is", value: false },
        ],
};
