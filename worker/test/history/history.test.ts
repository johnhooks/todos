import { describe, expect, it } from "vitest";
import { checkMeta } from "../../src/history/domain/write-meta";
import { historyTokens } from "../../src/history/tokens";
import { issueTokens } from "../../src/issue/tokens";
import { projectTokens } from "../../src/project/tokens";
import type { Timestamp } from "../../src/shared/types";
import type { Container } from "../../src/shared/infrastructure/container";
import { inContainer } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";

const at = "2026-10-14T09:00:00Z" as Timestamp;

const ofIssue = (c: Container, id: number) =>
  c
    .get(historyTokens.listHistory)
    .execute({ filters: [{ field: "issue_id", operator: "is", value: id }] }).items;
const none = { via: null, reason: null };

describe("recording history", () => {
  it("records nothing for a write that changed nothing", async () => {
    await inContainer(({ c, sql }) => {
      c.get(historyTokens.history).record("update_issue", at, none, []);
      expect(changesetCount(sql)).toBe(0);
    });
  });

  it("keeps one changeset per write with each of its changes", async () => {
    await inContainer(({ c }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      const other = c.get(issueTokens.addIssue).execute({ title: "b" });
      c.get(historyTokens.history).record("add_relation", at, { via: "cli", reason: null }, [
        {
          kind: "relation_added",
          issueId: id,
          relatedId: other,
          fields: { relation: [null, "blocks"] },
        },
        {
          kind: "relation_added",
          issueId: other,
          relatedId: id,
          fields: { relation: [null, "blocked_by"] },
        },
      ]);
      const sets = ofIssue(c, id);
      expect(sets.map((s) => s.op)).toEqual(["add_issue", "add_relation"]);
      // Only the change concerning this issue, naming the other end.
      expect(sets[1]?.changes).toEqual([
        {
          kind: "relation_added",
          issue_id: id,
          project_id: null,
          comment_id: null,
          related_id: other,
          fields: { relation: [null, "blocks"] },
        },
      ]);
    });
  });
});

describe("reading an issue's history", () => {
  it("keeps the order changesets were written in within the same second", async () => {
    await inContainer(({ c }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      const update = c.get(issueTokens.updateIssue);
      update.execute(id, { priority: "high" });
      update.execute(id, { priority: "low" });
      const fields = ofIssue(c, id).map((s) => s.changes[0]?.fields);
      expect(fields.slice(1)).toEqual([
        { priority: [null, "high"] },
        { priority: ["high", "low"] },
      ]);
    });
  });

  it("is still readable for a deleted issue, the delete included", async () => {
    await inContainer(({ c }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      c.get(issueTokens.deleteIssue).execute(id);
      expect(ofIssue(c, id).map((cs) => cs.op)).toEqual(["add_issue", "delete_issue"]);
    });
  });

  it("is not found for an issue that never existed", async () => {
    await inContainer(({ c }) => {
      expect(fails(() => ofIssue(c, 404))).toMatchObject({
        code: "not_found",
        message: "Issue 404 does not exist.",
      });
    });
  });
});

describe("where a write came from", () => {
  it("is trimmed, and empty means none", () => {
    expect(checkMeta({ via: " mcp /repo ", reason: "   " })).toEqual({
      via: "mcp /repo",
      reason: null,
    });
  });

  it("is one line", () => {
    expect(fails(() => checkMeta({ reason: "one\ntwo" }))).toMatchObject({
      code: "invalid",
      field: "reason",
    });
    expect(fails(() => checkMeta({ via: "a\tb" }))).toMatchObject({
      code: "invalid",
      field: "via",
    });
  });
});

describe("listing history", () => {
  const byIssue = (id: number) => ({ filters: [{ field: "issue_id", operator: "is", value: id }] });

  it("pages by changeset, not by change", async () => {
    await inContainer(({ c }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      const other = c.get(issueTokens.addIssue).execute({ title: "b" });
      // One changeset with two changes concerning the issue.
      c.get(historyTokens.history).record("add_relation", at, { via: null, reason: null }, [
        {
          kind: "relation_added",
          issueId: id,
          relatedId: other,
          fields: { relation: [null, "blocks"] },
        },
        { kind: "label_added", issueId: id, fields: { label: [null, "x"] } },
      ]);
      c.get(issueTokens.updateIssue).execute(id, { priority: "low" });
      const list = c.get(historyTokens.listHistory);
      const first = list.execute({ ...byIssue(id), perPage: 2 });
      expect(first).toMatchObject({ total: 3, total_pages: 2 });
      expect(first.items.map((s) => s.changes.length)).toEqual([1, 2]);
      expect(list.execute({ ...byIssue(id), perPage: 2, page: 2 }).items.map((s) => s.op)).toEqual([
        "update_issue",
      ]);
      expect(list.execute({ ...byIssue(id), perPage: 2, page: 3 })).toMatchObject({
        items: [],
        total: 3,
      });
    });
  });

  it("reads a project's own changes", async () => {
    await inContainer(({ c }) => {
      const project = c.get(projectTokens.addProject).execute({ name: "Launch" });
      c.get(issueTokens.addIssue).execute({ title: "in it", projectId: project });
      const sets = c
        .get(historyTokens.listHistory)
        .execute({ filters: [{ field: "project_id", operator: "is", value: project }] });
      expect(sets.items.map((s) => s.op)).toEqual(["add_project"]);
    });
  });

  it("filters by time, in the zone's days", async () => {
    await inContainer(({ c, clock }) => {
      clock.set("2026-10-15T03:00:00Z");
      const id = c.get(issueTokens.addIssue).execute({ title: "late" });
      const list = c.get(historyTokens.listHistory);
      const on = (day: string) =>
        list.execute({
          filters: [...byIssue(id).filters, { field: "at", operator: "on", value: day }],
        }).total;
      expect(on("2026-10-14")).toBe(1);
      expect(on("2026-10-15")).toBe(0);
    }, "America/Chicago");
  });

  it("reads every changeset with no filter, oldest first", async () => {
    await inContainer(({ c, clock }) => {
      c.get(issueTokens.addIssue).execute({ title: "a" });
      clock.advance(60);
      c.get(projectTokens.addProject).execute({ name: "Launch" });
      expect(
        c
          .get(historyTokens.listHistory)
          .execute()
          .items.map((s) => s.op),
      ).toEqual(["add_issue", "add_project"]);
    });
  });

  it("is not found for a project that never existed", async () => {
    await inContainer(({ c }) => {
      expect(
        fails(() =>
          c
            .get(historyTokens.listHistory)
            .execute({ filters: [{ field: "project_id", operator: "is", value: 404 }] }),
        ),
      ).toMatchObject({
        code: "not_found",
        message: "Project 404 does not exist.",
      });
    });
  });

  it("refuses a search and a sort other than at", async () => {
    await inContainer(({ c }) => {
      const list = c.get(historyTokens.listHistory);
      expect(fails(() => list.execute({ search: "x" }))).toMatchObject({
        field: "search",
        message: "This list cannot be searched.",
      });
      expect(fails(() => list.execute({ sort: { field: "id" } }))).toMatchObject({ field: "sort" });
    });
  });
});
