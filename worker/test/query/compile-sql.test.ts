import { describe, expect, it } from "vitest";
import { applyView } from "../../src/query/domain/apply-view";
import { allOf, compileSql } from "../../src/query/infrastructure/compile-sql";
import type { Filter, View } from "../../src/query/types";
import { fails } from "../support/errors";
import { mst, repeat, testList, testListSql } from "../support/test-list";

const where = (field: string, operator: string, value: unknown): Filter => ({
  field,
  operator,
  value,
});
const compile = (view: View) => compileSql(applyView(view, testList, mst), testListSql);
const at = (n: number) => `json_extract(?1, '$[${String(n)}]')`;
const each = (n: number) => `(SELECT value FROM json_each(?1, '$[${String(n)}]'))`;
const status = (n: number) => `i.status IN ${each(n)}`;

describe("compileSql", () => {
  it.each([
    ["defaults shown", {}, status(0), [["open", "waiting"]]],
    [
      "a default replaced",
      { filters: [where("status", "isAny", ["done", "dropped"])] },
      status(0),
      [["done", "dropped"]],
    ],
    [
      "isNot matching empty",
      { filters: [where("project_id", "isNot", 3)] },
      `((i.project_id IS NULL OR i.project_id != ${at(0)}) AND ${status(1)})`,
      [3, ["open", "waiting"]],
    ],
    [
      "null",
      { filters: [where("project_id", "is", null)] },
      `(i.project_id IS NULL AND ${status(0)})`,
      [["open", "waiting"]],
    ],
    [
      "not null",
      { filters: [where("project_id", "isNot", null)] },
      `(i.project_id IS NOT NULL AND ${status(0)})`,
      [["open", "waiting"]],
    ],
    [
      "an encoded enum",
      { filters: [where("priority", "is", "none")] },
      `(i.priority = ${at(0)} AND ${status(1)})`,
      [0, ["open", "waiting"]],
    ],
    [
      "a list column",
      { filters: [where("status", "isNone", ["done"])] },
      `(i.status IS NULL OR i.status NOT IN ${each(0)})`,
      [["done"]],
    ],
    [
      "a field with its own clause",
      { filters: [where("labels", "isAll", ["review", "ops"])] },
      `(labels(isAll, ${each(0)}) AND ${status(1)})`,
      [
        ["review", "ops"],
        ["open", "waiting"],
      ],
    ],
    [
      "due on or before",
      { filters: [where("due_on", "beforeInc", "2026-10-20")] },
      `(i.due_on <= ${at(0)} AND ${status(1)})`,
      ["2026-10-20", ["open", "waiting"]],
    ],
    [
      "closed on a day in the zone",
      { filters: [where("closed_at", "on", "2026-10-15")] },
      `((i.closed_at >= ${at(0)} AND i.closed_at < ${at(1)}) AND ${status(2)})`,
      ["2026-10-15T07:00:00Z", "2026-10-16T07:00:00Z", ["open", "waiting"]],
    ],
    [
      "after a day, from its end",
      { filters: [where("closed_at", "after", "2026-10-15")] },
      `(i.closed_at >= ${at(0)} AND ${status(1)})`,
      ["2026-10-16T07:00:00Z", ["open", "waiting"]],
    ],
    [
      "before a day, from its start",
      { filters: [where("closed_at", "before", "2026-10-15")] },
      `(i.closed_at < ${at(0)} AND ${status(1)})`,
      ["2026-10-15T07:00:00Z", ["open", "waiting"]],
    ],
    [
      "on or before a day, to its end",
      { filters: [where("closed_at", "beforeInc", "2026-10-15")] },
      `(i.closed_at < ${at(0)} AND ${status(1)})`,
      ["2026-10-16T07:00:00Z", ["open", "waiting"]],
    ],
    [
      "on or after an instant",
      { filters: [where("closed_at", "afterInc", "2026-10-15T09:00:00-07:00")] },
      `(i.closed_at >= ${at(0)} AND ${status(1)})`,
      ["2026-10-15T16:00:00Z", ["open", "waiting"]],
    ],
    [
      "after an instant",
      { filters: [where("closed_at", "after", "2026-10-15T09:00:00Z")] },
      `(i.closed_at > ${at(0)} AND ${status(1)})`,
      ["2026-10-15T09:00:00Z", ["open", "waiting"]],
    ],
    [
      "on or before an instant",
      { filters: [where("closed_at", "beforeInc", "2026-10-15T09:00:00Z")] },
      `(i.closed_at <= ${at(0)} AND ${status(1)})`,
      ["2026-10-15T09:00:00Z", ["open", "waiting"]],
    ],
    [
      "before an instant within a second, up to the next second",
      { filters: [where("closed_at", "before", "2026-10-15T09:00:00.5Z")] },
      `(i.closed_at < ${at(0)} AND ${status(1)})`,
      ["2026-10-15T09:00:01Z", ["open", "waiting"]],
    ],
    [
      "on or after an instant within a second, from the next second",
      { filters: [where("closed_at", "afterInc", "2026-10-15T09:00:00.5Z")] },
      `(i.closed_at >= ${at(0)} AND ${status(1)})`,
      ["2026-10-15T09:00:01Z", ["open", "waiting"]],
    ],
    [
      "after an instant within a second, past this second",
      { filters: [where("closed_at", "after", "2026-10-15T09:00:00.5Z")] },
      `(i.closed_at > ${at(0)} AND ${status(1)})`,
      ["2026-10-15T09:00:00Z", ["open", "waiting"]],
    ],
    [
      "on or before an instant within a second, up to this second",
      { filters: [where("closed_at", "beforeInc", "2026-10-15T09:00:00.5Z")] },
      `(i.closed_at <= ${at(0)} AND ${status(1)})`,
      ["2026-10-15T09:00:00Z", ["open", "waiting"]],
    ],
    [
      "a date after",
      { filters: [where("due_on", "after", "2026-10-20")] },
      `(i.due_on > ${at(0)} AND ${status(1)})`,
      ["2026-10-20", ["open", "waiting"]],
    ],
    [
      "a date on or after",
      { filters: [where("due_on", "afterInc", "2026-10-20")] },
      `(i.due_on >= ${at(0)} AND ${status(1)})`,
      ["2026-10-20", ["open", "waiting"]],
    ],
    [
      "a date before",
      { filters: [where("due_on", "before", "2026-10-20")] },
      `(i.due_on < ${at(0)} AND ${status(1)})`,
      ["2026-10-20", ["open", "waiting"]],
    ],
    [
      "a date on",
      { filters: [where("due_on", "on", "2026-10-20")] },
      `(i.due_on = ${at(0)} AND ${status(1)})`,
      ["2026-10-20", ["open", "waiting"]],
    ],
    [
      "a search",
      { search: " rebase " },
      `(instr(lower(i.title), lower(${at(0)})) > 0 AND ${status(1)})`,
      ["rebase", ["open", "waiting"]],
    ],
  ] as [string, View, string, unknown[]][])("%s", (_name, view, sqlWhere, args) => {
    const c = compile(view);
    expect(c.where).toBe(sqlWhere);
    expect(JSON.parse(c.args.json())).toEqual(args);
  });

  it.each([
    ["the default sort", {}, "i.priority = 0, i.priority ASC, i.created_at, i.id ASC"],
    [
      "due date descending, empty last",
      { sort: { field: "due_on", direction: "desc" } },
      "i.due_on IS NULL, i.due_on DESC, i.id DESC",
    ],
    ["ascending by default", { sort: { field: "id" } }, "i.id ASC, i.id ASC"],
  ] as [string, View, string][])("orders by %s", (_name, view, orderBy) => {
    expect(compile(view).orderBy).toBe(orderBy);
  });

  it("pages", () => {
    expect(compile({ page: 2, perPage: 20 })).toMatchObject({ limit: 20, offset: 20, skip: false });
    expect(compile({ page: 2 })).toMatchObject({ skip: true });
  });

  it("never writes a value into the SQL", () => {
    const evil = "x'); DROP TABLE issues; --";
    const c = compile({
      search: evil,
      filters: [
        where("labels", "isAny", [evil]),
        where("project_id", "is", 7),
        where("due_on", "before", "2026-10-20"),
      ],
    });
    for (const sql of [c.where, c.orderBy]) {
      for (const s of [evil, "DROP", "2026-10-20", "7"]) {
        expect(sql).not.toContain(s);
      }
    }
    expect(JSON.parse(c.args.json())).toEqual(expect.arrayContaining([evil, [evil]]));
    expect(fails(() => compile({ filters: [where("1=1) OR (1", "is", "x")] }))).toMatchObject({
      code: "invalid",
    });
    expect(fails(() => compile({ sort: { field: "id; DROP TABLE issues" } }))).toMatchObject({
      code: "invalid",
    });
  });

  it("nests 100 filters and their defaults about seven deep", () => {
    const c = compile({ filters: repeat(where("priority", "is", "urgent"), 100) });
    let depth = 0;
    let max = 0;
    for (const ch of c.where) {
      if (ch === "(") max = Math.max(max, ++depth);
      if (ch === ")") depth--;
    }
    expect(max).toBeLessThanOrEqual(10);
  });

  it("joins nothing as no condition", () => {
    expect(allOf([])).toBe("");
    expect(allOf(["a"])).toBe("a");
    expect(allOf(["a", "b", "c"])).toBe("(a AND (b AND c))");
  });
});
