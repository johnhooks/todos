import { describe, expect, it } from "vitest";
import { historyList } from "../../src/history/domain/history-list";
import { historyListSql } from "../../src/history/infrastructure/history-list-sql";
import { issueList } from "../../src/issue/domain/issue-list";
import { issueListSql } from "../../src/issue/infrastructure/issue-list-sql";
import { projectList } from "../../src/project/domain/project-list";
import { projectListSql } from "../../src/project/infrastructure/project-list-sql";
import type { ListSql } from "../../src/query/infrastructure/list-sql";
import type { ListSpec } from "../../src/query/types";

// Each list is defined twice, its rules in the domain and its SQL beside them;
// this keeps the halves naming the same fields and sorts.
describe.each([
  ["issues", issueList, issueListSql("2026-10-14", null)],
  ["projects", projectList, projectListSql],
  ["history", historyList, historyListSql],
] as [string, ListSpec, ListSql][])("the %s list", (_name, spec, sql) => {
  it("has SQL for exactly the fields its spec names", () => {
    expect(Object.keys(sql.fields).sort()).toEqual(Object.keys(spec.fields).sort());
  });

  it("has SQL for exactly the sorts its spec names, the default among them", () => {
    expect(Object.keys(sql.sorts).sort()).toEqual([...spec.sorts].sort());
    expect(spec.sorts).toContain(spec.defaultSort.field);
  });

  it("has search SQL only if it can be searched", () => {
    expect(sql.search !== undefined).toBe(spec.searchable);
  });

  it("names a field for each of its defaults", () => {
    for (const d of spec.defaults({})) {
      expect(Object.keys(spec.fields)).toContain(d.field);
    }
  });
});
