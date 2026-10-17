import { describe, expect, it } from "vitest";
import { checkMeta } from "../../src/history/domain/write-meta";
import { historyTokens } from "../../src/history/provider";
import { issueTokens } from "../../src/issue/provider";
import type { IssueId, Timestamp } from "../../src/shared/types";
import { inContainer } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount, markIssueDeleted } from "../support/rows";

const at = "2026-10-14T09:00:00Z" as Timestamp;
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
      const sets = c.get(historyTokens.getIssueHistory).execute(id);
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
      const fields = c
        .get(historyTokens.getIssueHistory)
        .execute(id)
        .map((s) => s.changes[0]?.fields);
      expect(fields.slice(1)).toEqual([
        { priority: [null, "high"] },
        { priority: ["high", "low"] },
      ]);
    });
  });

  it("is still readable for a deleted issue", async () => {
    await inContainer(({ c, sql }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      markIssueDeleted(sql, id);
      expect(c.get(historyTokens.getIssueHistory).execute(id)).toHaveLength(1);
    });
  });

  it("is not found for an issue that never existed", async () => {
    await inContainer(({ c }) => {
      expect(
        fails(() => c.get(historyTokens.getIssueHistory).execute(404 as IssueId)),
      ).toMatchObject({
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
