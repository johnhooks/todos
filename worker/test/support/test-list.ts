import type { ListSql } from "../../src/query/infrastructure/list-sql";
import type { ListSpec, Operator } from "../../src/query/types";
import { Zone } from "../../src/shared/domain/zone";

// testList is the Go query tests' testDefinition: a small list touching every
// kind, operator and default.
const dateOps: Operator[] = ["is", "isNot", "before", "beforeInc", "after", "afterInc", "on"];

export const testList: ListSpec = {
  fields: {
    status: {
      kind: "enum",
      values: ["open", "waiting", "done", "dropped"],
      ops: ["is", "isNot", "isAny", "isNone"],
    },
    priority: { kind: "enum", values: ["urgent", "none"], ops: ["is", "isAny"] },
    project_id: { kind: "id", ops: ["is", "isNot", "isAny"], nullable: true },
    labels: { kind: "text", ops: ["isAny", "isAll"] },
    due_on: { kind: "date", ops: dateOps, nullable: true },
    closed_at: {
      kind: "datetime",
      ops: ["is", "before", "beforeInc", "after", "afterInc", "on"],
      nullable: true,
    },
    snoozed: { kind: "bool", ops: ["is", "isAny"] },
  },
  sorts: ["priority", "due_on", "id"],
  defaultSort: { field: "priority", direction: "asc" },
  searchable: true,
  defaults: () => [{ field: "status", operator: "isAny", value: ["open", "waiting"] }],
};

// UTC-7 all year, the Go tests' MST.
export const mst = new Zone("Etc/GMT+7");

// The spec's 2^63 - 1, read as JSON.parse reads it: rounded to 2^63.
export const maxInt64 = Number("9223372036854775807");

export const repeat = <T>(x: T, n: number): T[] => Array.from({ length: n }, () => x);
export const ids = (n: number): number[] => Array.from({ length: n }, (_, i) => i + 1);

// testListSql is the SQL half of testList.
export const testListSql: ListSql = {
  fields: {
    status: { column: "i.status" },
    priority: { column: "i.priority", encode: (m) => (m === "urgent" ? 1 : 0) },
    project_id: { column: "i.project_id" },
    labels: { where: (op, values, args) => `labels(${op}, ${args.list(values as string[])})` },
    due_on: { column: "i.due_on" },
    closed_at: { column: "i.closed_at" },
    snoozed: { where: (_op, values, args) => `snoozed(${args.value(values[0] as boolean)})` },
  },
  sorts: {
    priority: { expr: "i.priority", empty: "i.priority = 0", then: ["i.created_at"] },
    due_on: { expr: "i.due_on", empty: "i.due_on IS NULL" },
    id: { expr: "i.id" },
  },
  id: "i.id",
  search: (text, args) => `instr(lower(i.title), lower(${args.value(text)})) > 0`,
};
