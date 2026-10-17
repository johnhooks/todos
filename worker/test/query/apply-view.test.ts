import { describe, expect, it } from "vitest";
import { applyView } from "../../src/query/domain/apply-view";
import { maxFilters, maxFilterValues, maxSearch, maxValues } from "../../src/query/domain/limits";
import { pageOf } from "../../src/query/domain/page";
import { parseView } from "../../src/query/domain/parse-view";
import type { Filter, View } from "../../src/query/types";
import { fails } from "../support/errors";
import { ids, maxInt64, mst, repeat, testList } from "../support/test-list";

const is = (field: string, value: unknown): Filter => ({ field, operator: "is", value });
const where = (field: string, operator: string, value: unknown): Filter => ({
  field,
  operator,
  value,
});
const apply = (view: View, spec = testList) => applyView(view, spec, mst);

describe("applyView refuses", () => {
  it.each([
    [
      "an unknown field",
      { filters: [is("assignee", "Sam")] },
      "filters[0]",
      'Filter 1: "assignee" is not a field',
    ],
    [
      "the second filter, naming it",
      { filters: [is("status", "done"), is("assignee", "Sam")] },
      "filters[1]",
      "Filter 2:",
    ],
    [
      "a field named like an Object method",
      { filters: [is("constructor", "x")] },
      "filters[0]",
      '"constructor"',
    ],
    [
      "an operator not allowed",
      { filters: [where("status", "before", "2026-10-20")] },
      "filters[0]",
      'status does not take the operator "before"',
    ],
    [
      "an unknown operator",
      { filters: [where("status", "equals", "done")] },
      "filters[0]",
      '"equals"',
    ],
    [
      "a value not allowed",
      { filters: [is("priority", "critical")] },
      "filters[0]",
      "priority must be urgent or none",
    ],
    [
      "a list value not allowed",
      { filters: [where("status", "isAny", ["done", "closed"])] },
      "filters[0]",
      "each status value must be",
    ],
    [
      "an empty list",
      { filters: [where("status", "isAny", [])] },
      "filters[0]",
      "needs a list of one or more values",
    ],
    [
      "one value for a list operator",
      { filters: [where("status", "isAny", "done")] },
      "filters[0]",
      "needs a list",
    ],
    ["null where not allowed", { filters: [is("status", null)] }, "filters[0]", "needs a value"],
    [
      "a date given to is",
      { filters: [is("due_on", "2026-10-20")] },
      "filters[0]",
      "takes only null",
    ],
    [
      "a time given to on",
      { filters: [where("closed_at", "on", "2026-10-15T09:00:00Z")] },
      "filters[0]",
      "needs a date, not a time",
    ],
    [
      "an unsortable field",
      { sort: { field: "labels", direction: "asc" } },
      "sort",
      'cannot be sorted by "labels"',
    ],
    ["a bad direction", { sort: { field: "id", direction: "up" } }, "sort", "asc or desc"],
    ["a negative perPage", { perPage: -1 }, "perPage", "perPage must be 0"],
    ["a negative page", { page: -1 }, "page", "page must be 1 or more"],
    [
      "too many filters",
      { filters: repeat(is("status", "open"), maxFilters + 1) },
      "filters",
      "at most 100 filters",
    ],
    [
      "too many values",
      { filters: [where("project_id", "isAny", ids(maxFilterValues + 1))] },
      "filters[0]",
      "project_id holds 501 values",
    ],
    [
      "too many values in all",
      {
        filters: repeat(
          where("project_id", "isAny", ids(maxFilterValues)),
          maxValues / maxFilterValues + 1,
        ),
      },
      "filters",
      "at most 5000 filter values",
    ],
    [
      "a search too long",
      { search: "é".repeat(maxSearch + 1) },
      "search",
      "at most 500 characters",
    ],
    ["a search too long in emoji", { search: "🚀".repeat(maxSearch + 1) }, "search", "it is 501"],
    ["a NUL in a search", { search: "a\0b" }, "search", "NUL"],
    [
      "a number for a text field",
      { filters: [where("labels", "isAny", [5])] },
      "filters[0]",
      "labels value must be a non-empty string",
    ],
    [
      "a string for an id field",
      { filters: [is("project_id", "1")] },
      "filters[0]",
      "project_id must be a positive whole number",
    ],
  ] as [string, View, string, string][])("%s", (_name, view, field, message) => {
    const err = fails(() => apply(view));
    expect(err).toMatchObject({ code: "invalid", field });
    expect(err.message).toContain(message);
  });

  it.each([
    ["snoozed", "isAny", [false, false], "distinct"],
    ["snoozed", "isAny", [true, false, true], "at most 2"],
    ["snoozed", "isAny", ["true"], "true or false"],
    ["snoozed", "isAny", [1], "true or false"],
    ["status", "isAny", ["open", "open"], "distinct"],
    ["status", "isNone", ["done", "done"], "distinct"],
    ["priority", "isAny", ["urgent", "none", "urgent"], "at most 2"],
  ])("invalid enum selection on %s with %s: %j", (field, operator, value, message) => {
    const err = fails(() => apply({ filters: [where(field, operator, value)] }));
    expect(err).toMatchObject({ code: "invalid", field: "filters[0]" });
    expect(err.message).toContain(message);
  });

  it("a search on a list that cannot be searched", () => {
    expect(fails(() => apply({ search: "x" }, { ...testList, searchable: false }))).toMatchObject({
      field: "search",
    });
  });
});

describe("applyView", () => {
  it.each([[true], [false], [true, false], [false, true]])(
    "accepts boolean selection %j",
    (...value) => {
      expect(apply({ filters: [where("snoozed", "isAny", value)] }).filters[0]?.values).toEqual(
        value,
      );
    },
  );

  it("accepts all enum members, even when there are more than two", () => {
    const values = ["open", "waiting", "done", "dropped"];
    expect(apply({ filters: [where("status", "isAny", values)] }).filters[0]?.values).toEqual(
      values,
    );
  });

  it("runs at the limits", () => {
    const labels = Array.from({ length: maxFilterValues }, (_, i) => `l${i}`);
    const filters = [
      ...repeat(is("status", "open"), maxFilters - 1),
      where("labels", "isAll", labels),
    ];
    const a = apply({ search: "é".repeat(maxSearch), filters });
    expect(a.filters).toHaveLength(maxFilters);
    expect(a.filters.at(-1)?.values).toHaveLength(maxFilterValues);
  });

  it("counts one copy of each default as free, so an applied view can be passed back", () => {
    const full = repeat(is("priority", "urgent"), maxFilters);
    const a = apply({ filters: full });
    expect(a.view.filters).toHaveLength(maxFilters + 1);
    const back = parseView(JSON.parse(JSON.stringify(a.view)));
    expect(() => apply(back)).not.toThrow();

    const def = where("status", "isAny", ["open", "waiting"]);
    expect(() => apply({ filters: [...full, def] })).not.toThrow();
    expect(fails(() => apply({ filters: [...full, def, def] }))).toMatchObject({
      field: "filters",
    });
    expect(
      fails(() => apply({ filters: [...full, where("status", "isAny", ["done"])] })),
    ).toMatchObject({ field: "filters" });
  });

  it("shows its defaults, its sort and its page", () => {
    expect(JSON.stringify(apply({}).view)).toBe(
      '{"filters":[{"field":"status","operator":"isAny","value":["open","waiting"]}],"sort":{"field":"priority","direction":"asc"},"page":1}',
    );
  });

  it("replaces a default with any filter on its field", () => {
    expect(apply({ filters: [where("status", "isAny", ["done", "dropped"])] }).filters).toEqual([
      { field: "status", operator: "isAny", values: ["done", "dropped"] },
    ]);
  });

  it("decodes a day in the zone and an instant", () => {
    const [day, instant] = apply({
      filters: [
        where("closed_at", "on", "2026-10-15"),
        where("closed_at", "afterInc", "2026-10-15T09:00:00-07:00"),
      ],
    }).filters;
    expect(day?.values).toEqual([
      { start: "2026-10-15T07:00:00Z", end: "2026-10-16T07:00:00Z", day: true },
    ]);
    expect(instant?.values).toEqual([
      { start: "2026-10-15T16:00:00Z", end: "2026-10-15T16:00:00Z", day: false },
    ]);
  });

  it("keeps null as no values, and trims the search", () => {
    const a = apply({ search: " rebase ", filters: [is("project_id", null)] });
    expect(a.search).toBe("rebase");
    expect(a.filters[0]).toEqual({ field: "project_id", operator: "is", values: [] });
    expect(apply({ search: "  " }).search).toBeNull();
  });

  it("defaults the sort direction to ascending", () => {
    expect(apply({ sort: { field: "id" } }).sort).toEqual({ field: "id", direction: "asc" });
  });
});

describe("paging", () => {
  it.each([
    ["the first page by default", {}, { limit: 0, offset: 0, beyond: false }],
    ["the second page", { page: 2, perPage: 20 }, { limit: 20, offset: 20, beyond: false }],
    ["page 2 with no limit", { page: 2 }, { beyond: true }],
    ["a page too far to count", { page: maxInt64, perPage: 2 }, { beyond: true }],
    [
      "a perPage too large to hold exactly",
      { perPage: maxInt64 },
      { limit: Number.MAX_SAFE_INTEGER, offset: 0, beyond: false },
    ],
    ["the second page of a huge perPage", { page: 2, perPage: maxInt64 }, { beyond: true }],
  ] as [string, View, object][])("%s", (_name, view, want) => {
    expect(apply(view)).toMatchObject(want);
  });

  it.each([
    ["nothing", 0, 20, 0],
    ["nothing, everything on one page", 0, 0, 0],
    ["everything on one page", 45, 0, 1],
    ["exact", 40, 20, 2],
    ["a partial last page", 45, 20, 3],
    ["a huge perPage", 3, maxInt64, 1],
  ])("counts pages for %s", (_name, total, perPage, pages) => {
    const p = pageOf([], apply(perPage > 0 ? { perPage } : {}), total);
    expect(p).toMatchObject({ total, total_pages: pages, page: 1 });
  });
});
