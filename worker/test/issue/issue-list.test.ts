import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import { labelTokens } from "../../src/label/tokens";
import { projectTokens } from "../../src/project/tokens";
import { maxFilters, maxFilterValues, maxSearch, maxValues } from "../../src/query/domain/limits";
import { parseView } from "../../src/query/domain/parse-view";
import type { Filter, View } from "../../src/query/types";
import type { IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { markIssueDeleted } from "../support/rows";
import { ids, maxInt64, repeat } from "../support/test-list";

const f = (field: string, operator: string, value: unknown): Filter => ({ field, operator, value });
const everyStatus = f("status", "isAny", ["open", "waiting", "done", "dropped"]);
const list = (w: Wired, view: View = {}) => w.c.get(issueTokens.listIssues).execute(view);
const titles = (w: Wired, view: View = {}) => list(w, view).items.map((i) => i.title);

describe("issue filters", () => {
  // Closed yesterday and closed today, with today the 14th.
  const setUp = (w: Wired) => {
    const project = w.c.get(projectTokens.addProject).execute({ name: "Billing" });
    const add = w.c.get(issueTokens.addIssue);
    const both = add.execute({ title: "both labels", priority: "high", projectId: project });
    const review = add.execute({ title: "review only" });
    add.execute({ title: "no labels" });
    w.c.get(labelTokens.addLabel).execute(both, "review");
    w.c.get(labelTokens.addLabel).execute(both, "billing");
    w.c.get(labelTokens.addLabel).execute(review, "review");
    w.clock.set("2026-10-13T18:00:00Z");
    w.c
      .get(issueTokens.updateIssue)
      .execute(add.execute({ title: "closed yesterday" }), { status: "done" });
    w.clock.set("2026-10-14T09:00:00Z");
    w.c
      .get(issueTokens.updateIssue)
      .execute(add.execute({ title: "closed today" }), { status: "dropped" });
  };

  it.each([
    ["no priority", [f("priority", "is", "none")], ["review only", "no labels"]],
    ["priority excluded", [f("priority", "isNone", ["none"])], ["both labels"]],
    ["no project", [f("project_id", "is", null)], ["review only", "no labels"]],
    ["any project", [f("project_id", "isNot", null)], ["both labels"]],
    ["labels all", [f("labels", "isAll", ["review", "billing"])], ["both labels"]],
    ["labels all, one missing", [f("labels", "isAll", ["review", "ops"])], []],
    [
      "labels all, repeated in another case",
      [f("labels", "isAll", ["review", "REVIEW"])],
      ["both labels", "review only"],
    ],
    ["labels any", [f("labels", "isAny", ["review", "billing"])], ["both labels", "review only"]],
    ["labels none", [f("labels", "isNone", ["billing"])], ["review only", "no labels"]],
    ["status excluded", [f("status", "isNot", "open")], ["closed yesterday", "closed today"]],
    ["closed today", [everyStatus, f("closed_at", "on", "2026-10-14")], ["closed today"]],
    [
      "closed before today",
      [everyStatus, f("closed_at", "before", "2026-10-14")],
      ["closed yesterday"],
    ],
    [
      "never closed",
      [everyStatus, f("closed_at", "is", null)],
      ["both labels", "review only", "no labels"],
    ],
    ["two filters", [f("status", "is", "open"), f("priority", "is", "high")], ["both labels"]],
  ])("%s", async (_name, filters, want) => {
    await inContainer((w) => {
      setUp(w);
      expect(titles(w, { filters })).toEqual(want);
    });
  });

  it("finds an issue by who it waits on or is owed to, ignoring ASCII case", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "waiting", status: "waiting", waitingOn: "Sam" });
      add.execute({ title: "owed", owedTo: "sam" });
      add.execute({ title: "other", owedTo: "Ana" });
      expect(titles(w, { filters: [f("person", "is", "SAM")] }).sort()).toEqual([
        "owed",
        "waiting",
      ]);
    });
  });

  it("filters by a sub-issue's parent", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      const parent = add.execute({ title: "parent" });
      add.execute({ title: "child", parentId: parent });
      expect(titles(w, { filters: [f("parent_id", "is", parent)] })).toEqual(["child"]);
      expect(titles(w, { filters: [f("parent_id", "is", null)] })).toEqual(["parent"]);
    });
  });

  it("matches due on or before a day, and not undated issues", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "due 20th", dueOn: "2026-10-20" });
      add.execute({ title: "due 21st", dueOn: "2026-10-21" });
      add.execute({ title: "undated" });
      expect(titles(w, { filters: [f("due_on", "beforeInc", "2026-10-20")] })).toEqual([
        "due 20th",
      ]);
    });
  });

  it("refuses the link and blocked fields until links and relations are ported", async () => {
    await inContainer((w) => {
      for (const field of ["link", "blocked"]) {
        const err = fails(() =>
          list(w, { filters: [f(field, "is", field === "link" ? "acme/repo#12" : true)] }),
        );
        expect(err).toMatchObject({ code: "invalid", field: "filters[0]" });
        expect(err.message).toContain(`"${field}" is not a field`);
      }
    });
  });

  it("refuses an empty list value", async () => {
    await inContainer((w) => {
      expect(fails(() => list(w, { filters: [f("status", "isAny", [])] }))).toMatchObject({
        field: "filters[0]",
      });
    });
  });
});

describe("searching issues", () => {
  it("matches title or notes ignoring ASCII case", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "Write the plan" });
      add.execute({ title: "Other", notes: "about the PLAN" });
      add.execute({ title: "Nothing" });
      expect(titles(w, { search: "PLAN" }).sort()).toEqual(["Other", "Write the plan"]);
    });
  });

  it("matches a label ignoring ASCII case", async () => {
    await inContainer((w) => {
      const id = w.c.get(issueTokens.addIssue).execute({ title: "labelled" });
      w.c.get(issueTokens.addIssue).execute({ title: "bare" });
      w.c.get(labelTokens.addLabel).execute(id, "Review");
      expect(titles(w, { filters: [f("labels", "isAny", ["review"])] })).toEqual(["labelled"]);
    });
  });

  it("matches % and _ as themselves", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "100% done" });
      add.execute({ title: "1000 done" });
      expect(titles(w, { search: "0%" })).toEqual(["100% done"]);
      expect(titles(w, { search: "_" })).toEqual([]);
    });
  });

  it("compares letters outside ASCII as written", async () => {
    await inContainer((w) => {
      w.c.get(issueTokens.addIssue).execute({ title: "Équipe" });
      expect(titles(w, { search: "Équipe" })).toEqual(["Équipe"]);
      expect(titles(w, { search: "équipe" })).toEqual([]);
    });
  });
});

describe("snoozed and deleted issues", () => {
  it.each([false, true, "both"] as const)("rejects 500 snooze values: %s", async (value) => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "awake" });
      add.execute({ title: "snoozed", snoozedUntil: "2026-11-01" });
      const values = Array.from({ length: maxFilterValues }, (_, i) =>
        value === "both" ? i % 2 === 0 : value,
      );
      expect(fails(() => list(w, { filters: [f("snoozed", "isAny", values)] }))).toMatchObject({
        code: "invalid",
        field: "filters[0]",
      });
    });
  });

  it("are left out by default and listed when asked for", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "awake" });
      const snoozed = add.execute({ title: "snoozed", snoozedUntil: "2026-11-01" });
      const done = add.execute({ title: "done", status: "done" });
      expect(titles(w, { filters: [f("snoozed", "is", true)] })).toEqual(["snoozed"]);
      expect(titles(w, { filters: [f("snoozed", "isAny", [true, false])] })).toEqual([
        "awake",
        "snoozed",
      ]);

      markIssueDeleted(w.sql, snoozed);
      markIssueDeleted(w.sql, done);
      const page = list(w, { filters: [f("deleted", "is", true)] });
      expect(page.items.map((i) => i.title)).toEqual(["snoozed", "done"]);
      expect(page.view.filters).toEqual([f("deleted", "is", true)]);
    });
  });
});

describe("sorting issues", () => {
  it.each([
    [
      "due date descending, empty last",
      { field: "due_on", direction: "desc" },
      ["due 20th", "due 16th", "undated"],
    ],
    [
      "due date ascending, empty last",
      { field: "due_on", direction: "asc" },
      ["due 16th", "due 20th", "undated"],
    ],
    [
      "recently changed",
      { field: "updated_at", direction: "desc" },
      ["due 20th", "undated", "due 16th"],
    ],
    [
      "title ignoring ASCII case",
      { field: "title", direction: "asc" },
      ["due 16th", "due 20th", "undated"],
    ],
    ["newest first", { field: "id", direction: "desc" }, ["undated", "due 20th", "due 16th"]],
  ])("%s", async (_name, sort, want) => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      add.execute({ title: "due 16th", dueOn: "2026-10-16" });
      w.clock.advance(60);
      const old = add.execute({ title: "due 20th", dueOn: "2026-10-20" });
      w.clock.advance(60);
      add.execute({ title: "undated" });
      w.clock.advance(60);
      w.c.get(issueTokens.updateIssue).execute(old, { notes: "touched" });
      expect(titles(w, { sort })).toEqual(want);
    });
  });

  it("sorts titles ignoring ASCII case", async () => {
    await inContainer((w) => {
      for (const title of ["b", "A", "c"]) w.c.get(issueTokens.addIssue).execute({ title });
      expect(titles(w, { sort: { field: "title" } })).toEqual(["A", "b", "c"]);
    });
  });

  it("refuses a field that cannot be sorted", async () => {
    await inContainer((w) => {
      expect(fails(() => list(w, { sort: { field: "labels" } }))).toMatchObject({ field: "sort" });
    });
  });
});

describe("paging issues", () => {
  // 45 issues on three due dates, so the sort has long runs of ties.
  const setUp = (w: Wired): number[] => {
    const all: number[] = [];
    for (let i = 0; i < 45; i++) {
      const dueOn = ["2026-10-16", "2026-10-17", null][i % 3] ?? null;
      all.push(w.c.get(issueTokens.addIssue).execute({ title: "x", dueOn }));
      w.clock.advance(1);
    }
    return all;
  };
  const byDue: View["sort"] = { field: "due_on", direction: "asc" };

  it("returns the 21st to 40th on page 2 of 20, with the total and pages", async () => {
    await inContainer((w) => {
      setUp(w);
      const full = list(w, { sort: byDue }).items.map((i) => i.id);
      const page = list(w, { sort: byDue, page: 2, perPage: 20 });
      expect(page.items.map((i) => i.id)).toEqual(full.slice(20, 40));
      expect(page).toMatchObject({ total: 45, total_pages: 3, page: 2, per_page: 20 });
    });
  });

  it("returns nothing past the end, with the same total", async () => {
    await inContainer((w) => {
      setUp(w);
      expect(list(w, { page: 4, perPage: 20 })).toMatchObject({
        items: [],
        total: 45,
        total_pages: 3,
      });
      expect(list(w)).toMatchObject({ total: 45, total_pages: 1, page: 1 });
      expect(list(w, { page: 2 })).toMatchObject({ items: [], total: 45 });
      expect(list(w, { search: "nothing like this" })).toMatchObject({
        items: [],
        total: 0,
        total_pages: 0,
      });
    });
  });

  it("neither repeats nor skips an issue across pages with ties", async () => {
    await inContainer((w) => {
      const all = setUp(w);
      for (const direction of ["asc", "desc"]) {
        const seen: number[] = [];
        for (let p = 1; ; p++) {
          const page = list(w, { sort: { field: "due_on", direction }, page: p, perPage: 7 });
          if (page.items.length === 0) break;
          seen.push(...page.items.map((i) => i.id));
        }
        expect([...seen].sort((a, b) => a - b)).toEqual(all);
      }
    });
  });

  it("refuses negative paging", async () => {
    await inContainer((w) => {
      expect(fails(() => list(w, { perPage: -1 }))).toMatchObject({ field: "perPage" });
      expect(fails(() => list(w, { page: -1 }))).toMatchObject({ field: "page" });
    });
  });

  it("counts a page too far to count as past the end, and a huge perPage as every match", async () => {
    await inContainer((w) => {
      for (let i = 0; i < 3; i++) w.c.get(issueTokens.addIssue).execute({ title: "x" });
      expect(list(w, { page: maxInt64, perPage: 2 })).toMatchObject({
        items: [],
        total: 3,
        total_pages: 2,
      });
      const huge = list(w, { perPage: maxInt64 });
      expect(huge.items).toHaveLength(3);
      expect(huge).toMatchObject({ total: 3, total_pages: 1 });
    });
  });
});

describe("issue views at the limits", () => {
  const search = "é".repeat(maxSearch);
  const labels = (n: number) => Array.from({ length: n }, (_, i) => `l${i}`);
  const atLimits = (text: string, filters: number, labelCount: number): View => ({
    search: text,
    filters: [
      ...repeat(f("status", "is", "open"), filters - 1),
      f("labels", "isAll", labels(labelCount)),
    ],
  });
  const setUp = (w: Wired) => {
    const id = w.c.get(issueTokens.addIssue).execute({ title: search });
    w.c.get(labelTokens.addLabel).execute(id, "l0");
    w.c.get(labelTokens.addLabel).execute(id, "l1");
  };

  it.each([
    // Only l0 and l1 exist, so isAll over 500 matches nothing; over the two
    // that exist, the long view still matches.
    ["at the limits", atLimits(search, maxFilters, maxFilterValues), 0],
    ["at the filter and search limits, matching", atLimits(search, maxFilters, 2), 1],
    [
      "every value a view may hold",
      {
        filters: repeat(f("parent_id", "isAny", ids(maxFilterValues)), maxValues / maxFilterValues),
      },
      0,
    ],
  ] as [string, View, number][])("run %s", async (_name, view, want) => {
    await inContainer((w) => {
      setUp(w);
      expect(list(w, view).items).toHaveLength(want);
    });
  });

  it.each([
    ["one filter too many", atLimits(search, maxFilters + 1, 2), "filters"],
    [
      "one label too many",
      atLimits(search, maxFilters, maxFilterValues + 1),
      `filters[${maxFilters - 1}]`,
    ],
    ["one character too many", atLimits(`${search}é`, maxFilters, 2), "search"],
    [
      "one value too many in all",
      {
        filters: [
          ...repeat(f("parent_id", "isAny", ids(maxFilterValues)), maxValues / maxFilterValues),
          f("parent_id", "is", 1),
        ],
      },
      "filters",
    ],
  ] as [string, View, string][])("refuse %s", async (_name, view, field) => {
    await inContainer((w) => {
      setUp(w);
      expect(fails(() => list(w, view))).toMatchObject({ code: "invalid", field });
    });
  });

  it("returns an applied view at the limits that runs when passed back", async () => {
    await inContainer((w) => {
      w.c.get(issueTokens.addIssue).execute({ title: "open" });
      w.c.get(projectTokens.addProject).execute({ name: "Billing" });
      const issues = list(w, { filters: repeat(f("status", "is", "open"), maxFilters) });
      const back = parseView(JSON.parse(JSON.stringify(issues.view)));
      expect(back.filters).toHaveLength(maxFilters + 2);
      expect(list(w, back).items).toHaveLength(issues.items.length);

      const projects = w.c.get(projectTokens.listProjects);
      const first = projects.execute({ filters: repeat(f("status", "is", "active"), maxFilters) });
      expect(
        projects.execute(parseView(JSON.parse(JSON.stringify(first.view)))).items,
      ).toHaveLength(1);
    });
  });

  it("refuses a second copy of a default filter", async () => {
    await inContainer((w) => {
      const filters = [
        ...repeat(f("status", "is", "open"), maxFilters),
        f("deleted", "is", false),
        f("deleted", "is", false),
      ];
      expect(fails(() => list(w, { filters }))).toMatchObject({ field: "filters" });
    });
  });
});

describe("the applied view", () => {
  it("shows the defaults, the default sort and the page", async () => {
    await inContainer((w) => {
      expect(list(w).view).toEqual({
        filters: [
          f("status", "isAny", ["open", "waiting"]),
          f("snoozed", "is", false),
          f("deleted", "is", false),
        ],
        sort: { field: "priority", direction: "asc" },
        page: 1,
      });
    });
  });
});

describe("days in the time zone", () => {
  it("counts an issue closed at 03:00 UTC as closed the day before in Chicago", async () => {
    await inContainer((w) => {
      w.clock.set("2026-10-15T03:00:00Z");
      const id = w.c.get(issueTokens.addIssue).execute({ title: "late" });
      w.c.get(issueTokens.updateIssue).execute(id, { status: "done" });
      expect(titles(w, { filters: [everyStatus, f("closed_at", "on", "2026-10-14")] })).toEqual([
        "late",
      ]);
      expect(titles(w, { filters: [everyStatus, f("closed_at", "on", "2026-10-15")] })).toEqual([]);
    }, "America/Chicago");
  });

  it("ends a snooze on the zone's date", async () => {
    await inContainer((w) => {
      w.clock.set("2026-10-15T03:00:00Z");
      w.c.get(issueTokens.addIssue).execute({ title: "snoozed", snoozedUntil: "2026-10-15" });
      expect(titles(w)).toEqual([]);
      w.clock.set("2026-10-15T05:00:00Z");
      expect(titles(w)).toEqual(["snoozed"]);
    }, "America/Chicago");
  });

  it("keeps adjacent date filters separate across a skipped midnight", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      w.clock.set("2026-09-06T03:30:00Z");
      add.execute({ title: "previous day" });
      w.clock.set("2026-09-06T04:00:00Z");
      add.execute({ title: "first instant" });
      expect(titles(w, { filters: [f("created_at", "on", "2026-09-05")] })).toEqual([
        "previous day",
      ]);
      expect(titles(w, { filters: [f("created_at", "on", "2026-09-06")] })).toEqual([
        "first instant",
      ]);
    }, "America/Santiago");
  });

  it("uses UTC days with no setting", async () => {
    await inContainer((w) => {
      w.clock.set("2026-10-15T03:00:00Z");
      const id = w.c.get(issueTokens.addIssue).execute({ title: "late" });
      w.c.get(issueTokens.updateIssue).execute(id, { status: "done" });
      expect(titles(w, { filters: [everyStatus, f("closed_at", "on", "2026-10-15")] })).toEqual([
        "late",
      ]);
      expect(titles(w, { filters: [everyStatus, f("closed_at", "on", "2026-10-14")] })).toEqual([]);
    }, "");
  });
});

describe("times at the edges", () => {
  it("compares an instant within a second exactly with stored whole seconds", async () => {
    await inContainer((w) => {
      w.clock.set("2026-10-14T09:00:00Z");
      const id = w.c.get(issueTokens.addIssue).execute({ title: "closed at nine" });
      w.c.get(issueTokens.updateIssue).execute(id, { status: "done" });
      const closed = (operator: string) =>
        titles(w, { filters: [everyStatus, f("closed_at", operator, "2026-10-14T09:00:00.500Z")] });
      expect(closed("before")).toEqual(["closed at nine"]);
      expect(closed("beforeInc")).toEqual(["closed at nine"]);
      expect(closed("after")).toEqual([]);
      expect(closed("afterInc")).toEqual([]);
    });
  });

  it("runs a filter on the last day and on an instant past it", async () => {
    await inContainer((w) => {
      const id = w.c.get(issueTokens.addIssue).execute({ title: "closed" });
      w.c.get(issueTokens.updateIssue).execute(id, { status: "done" });
      const closed = (operator: string, value: string) =>
        titles(w, { filters: [everyStatus, f("closed_at", operator, value)] });
      expect(closed("before", "9999-12-31")).toEqual(["closed"]);
      expect(closed("beforeInc", "9999-12-31")).toEqual(["closed"]);
      expect(closed("after", "9999-12-31")).toEqual([]);
      expect(closed("before", "9999-12-31T23:59:59-01:00")).toEqual(["closed"]);
    }, "America/Chicago");
  });
});

describe("a large page", () => {
  it("returns all 40,000 issues with their labels", async () => {
    await inContainer((w) => {
      const n = 40000;
      w.c.get(issueTokens.addIssue).execute({ title: "issue" });
      w.sql.run(
        `WITH RECURSIVE n(i) AS (SELECT 2 UNION ALL SELECT i + 1 FROM n WHERE i < ?)
         INSERT INTO issues (title, status, priority, source, created_at, updated_at)
         SELECT title, status, priority, source, created_at, updated_at FROM issues, n WHERE id = 1`,
        n,
      );
      w.c.get(labelTokens.addLabel).execute(n as IssueId, "review");
      const page = list(w, { sort: { field: "id" } });
      expect(page).toMatchObject({ total: n, total_pages: 1 });
      expect(page.items).toHaveLength(n);
      expect(page.items.at(-1)).toMatchObject({ id: n, labels: ["review"] });
    });
  });
});
