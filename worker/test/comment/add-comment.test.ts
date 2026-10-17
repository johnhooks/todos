import { describe, expect, it } from "vitest";
import { commentTokens } from "../../src/comment/provider";
import { issueTokens } from "../../src/issue/provider";
import type { IssueId } from "../../src/shared/types";
import { inContainer } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount, markCommentDeleted, markIssueDeleted } from "../support/rows";

describe("adding a comment", () => {
  it("stores it, moves the issue's updated time and leaves its notes alone", async () => {
    await inContainer(({ c, clock, sql }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a", notes: "keep" });
      clock.advance(60);
      const comment = c
        .get(commentTokens.addComment)
        .execute(id, "Looks good.\r\n\r\nShip it.", { via: "mcp" });
      const issue = c.get(issueTokens.getIssue).execute(id);
      expect(issue).toMatchObject({ notes: "keep", updated_at: "2026-10-14T09:01:00Z" });
      expect(issue.comments).toEqual([
        { id: comment, body: "Looks good.\n\nShip it.", created_at: "2026-10-14T09:01:00Z" },
      ]);
      expect(
        sql.one(
          "SELECT kind, issue_id, comment_id, fields FROM changes WHERE kind = 'comment_added'",
        ),
      ).toEqual({
        kind: "comment_added",
        issue_id: id,
        comment_id: comment,
        fields: "{}",
      });
    });
  });

  it("leaves a deleted comment out when its issue is read", async () => {
    await inContainer(({ c, sql }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      const first = c.get(commentTokens.addComment).execute(id, "first");
      c.get(commentTokens.addComment).execute(id, "second");
      markCommentDeleted(sql, first);
      expect(
        c
          .get(issueTokens.getIssue)
          .execute(id)
          .comments.map((x) => x.body),
      ).toEqual(["second"]);
    });
  });

  it.each([
    ["only invisible characters", `${String.fromCodePoint(0x200b)} \n`, /cannot be empty/],
    ["a control character", `a${String.fromCodePoint(0x1b)}b`, /control/],
  ])("refuses %s", async (_name, body, message) => {
    await inContainer(({ c, sql }) => {
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      const err = fails(() => c.get(commentTokens.addComment).execute(id, body));
      expect(err).toMatchObject({ code: "invalid", field: "body" });
      expect(err.message).toMatch(message);
      expect(changesetCount(sql)).toBe(1);
    });
  });

  it("refuses a missing issue and a deleted one", async () => {
    await inContainer(({ c, sql }) => {
      const add = c.get(commentTokens.addComment);
      expect(fails(() => add.execute(404 as IssueId, "x"))).toMatchObject({ code: "not_found" });
      const id = c.get(issueTokens.addIssue).execute({ title: "a" });
      markIssueDeleted(sql, id);
      expect(fails(() => add.execute(id, "x"))).toMatchObject({ code: "conflict" });
    });
  });
});
