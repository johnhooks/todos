import { describe, expect, it } from "vitest";
import { issueTokens } from "../../src/issue/tokens";
import { labelTokens } from "../../src/label/tokens";
import type { IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";

const labelChanges = (w: Wired) =>
  w.sql.all<{ kind: string; fields: string }>(
    "SELECT kind, fields FROM changes WHERE kind IN ('label_added', 'label_removed') ORDER BY id",
  );

const updatedAt = (w: Wired, id: IssueId) => w.c.get(issueTokens.repository).find(id)?.updatedAt;

describe("adding a label", () => {
  it("creates it on first use and keeps the first spelling for every issue", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      const [a, b] = [add.execute({ title: "a" }), add.execute({ title: "b" })];
      w.c.get(labelTokens.addLabel).execute(a, " Review ");
      w.c.get(labelTokens.addLabel).execute(b, "REVIEW");
      expect(w.sql.all("SELECT name FROM labels")).toEqual([{ name: "Review" }]);
      expect(w.c.get(issueTokens.getIssue).execute(b).labels).toEqual(["Review"]);
      expect(labelChanges(w).map((r) => r.fields)).toEqual([
        JSON.stringify({ label: [null, "Review"] }),
        JSON.stringify({ label: [null, "Review"] }),
      ]);
    });
  });

  it("moves the issue's updated time, and changes nothing when already there", async () => {
    await inContainer((w) => {
      const id = w.c.get(issueTokens.addIssue).execute({ title: "a" });
      w.clock.advance(60);
      expect(w.c.get(labelTokens.addLabel).execute(id, "review")).toBe(true);
      expect(updatedAt(w, id)).toBe("2026-10-14T09:01:00Z");
      w.clock.advance(60);
      expect(w.c.get(labelTokens.addLabel).execute(id, "Review")).toBe(false);
      expect(updatedAt(w, id)).toBe("2026-10-14T09:01:00Z");
      expect(changesetCount(w.sql)).toBe(2);
    });
  });

  it("refuses a missing issue, a deleted one and an empty name", async () => {
    await inContainer((w) => {
      const add = w.c.get(labelTokens.addLabel);
      expect(fails(() => add.execute(404 as IssueId, "x"))).toMatchObject({ code: "not_found" });
      const id = w.c.get(issueTokens.addIssue).execute({ title: "a" });
      expect(fails(() => add.execute(id, " "))).toMatchObject({ code: "invalid", field: "label" });
      w.c.get(issueTokens.deleteIssue).execute(id);
      expect(fails(() => add.execute(id, "x"))).toMatchObject({ code: "conflict" });
      expect(w.sql.all("SELECT name FROM labels")).toEqual([]);
    });
  });
});

describe("removing a label", () => {
  it("takes it off the issue but keeps it for later use", async () => {
    await inContainer((w) => {
      const id = w.c.get(issueTokens.addIssue).execute({ title: "a" });
      w.c.get(labelTokens.addLabel).execute(id, "Review");
      expect(w.c.get(labelTokens.removeLabel).execute(id, "review")).toBe(true);
      expect(w.c.get(issueTokens.getIssue).execute(id).labels).toEqual([]);
      expect(w.sql.all("SELECT name FROM labels")).toEqual([{ name: "Review" }]);
      expect(labelChanges(w).at(-1)).toEqual({
        kind: "label_removed",
        fields: JSON.stringify({ label: ["Review", null] }),
      });
    });
  });

  it("changes nothing when the issue does not have it", async () => {
    await inContainer((w) => {
      const [a, b] = [
        w.c.get(issueTokens.addIssue).execute({ title: "a" }),
        w.c.get(issueTokens.addIssue).execute({ title: "b" }),
      ];
      w.c.get(labelTokens.addLabel).execute(a, "Review");
      const before = changesetCount(w.sql);
      expect(w.c.get(labelTokens.removeLabel).execute(b, "Review")).toBe(false);
      expect(changesetCount(w.sql)).toBe(before);
    });
  });

  it("refuses a missing issue", async () => {
    await inContainer((w) => {
      expect(
        fails(() => w.c.get(labelTokens.removeLabel).execute(404 as IssueId, "x")),
      ).toMatchObject({ code: "not_found" });
    });
  });

  it("names a label that does not exist", async () => {
    await inContainer((w) => {
      const id = w.c.get(issueTokens.addIssue).execute({ title: "a" });
      expect(fails(() => w.c.get(labelTokens.removeLabel).execute(id, "nope"))).toMatchObject({
        code: "not_found",
        message: 'Label "nope" does not exist.',
      });
    });
  });
});

// The Go app's TestListLabelsCounts, with the Label counts scenario and the
// label part of TestDeletedIssuesInReads.
describe("listing labels", () => {
  it("counts open and waiting live issues, ordered by name ignoring case", async () => {
    await inContainer((w) => {
      const add = w.c.get(issueTokens.addIssue);
      const label = (id: IssueId, name: string) => w.c.get(labelTokens.addLabel).execute(id, name);
      for (const input of [
        { title: "a" },
        { title: "b", status: "waiting", waitingOn: "QA" },
        { title: "c", status: "done" },
      ]) {
        label(add.execute(input), "review");
      }
      const deleted = add.execute({ title: "deleted" });
      label(deleted, "review");
      w.c.get(issueTokens.deleteIssue).execute(deleted);
      label(add.execute({ title: "d" }), "Alpha");
      const unused = add.execute({ title: "e", status: "dropped" });
      label(unused, "zed");
      expect(w.c.get(labelTokens.listLabels).execute()).toEqual([
        { name: "Alpha", open_issues: 1 },
        { name: "review", open_issues: 2 },
        { name: "zed", open_issues: 0 },
      ]);
    });
  });
});
