import { describe, expect, it } from "vitest";
import { commentTokens } from "../../src/comment/tokens";
import { issueTokens } from "../../src/issue/tokens";
import type { CommentId, IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";

const detail = (w: Wired, id: IssueId) => w.c.get(issueTokens.getIssue).execute(id);
const del = (w: Wired, id: CommentId) => {
  w.c.get(commentTokens.deleteComment).execute(id);
};
const restore = (w: Wired, id: CommentId) => {
  w.c.get(commentTokens.restoreComment).execute(id);
};
const purge = (w: Wired, id: CommentId) => {
  w.c.get(commentTokens.purgeComment).execute(id);
};
const stored = (w: Wired) => w.sql.one<{ n: number }>("SELECT count(*) AS n FROM comments")?.n;

// setUp adds an issue with two comments, the second to be deleted, and moves
// the clock on an hour.
function setUp<T>(fn: (w: Wired, issue: IssueId, comment: CommentId) => T): Promise<T> {
  return inContainer((w) => {
    const issue = w.c.get(issueTokens.addIssue).execute({ title: "a" });
    w.c.get(commentTokens.addComment).execute(issue, "keep");
    const comment = w.c
      .get(commentTokens.addComment)
      .execute(issue, "PM wants the existing checkout flow");
    w.clock.advance(3600);
    return fn(w, issue, comment);
  });
}

// The Go app's TestDeleteComment cases.
describe("a comment", () => {
  it("is hidden once deleted, moving the issue's updated time", async () => {
    await setUp((w, issue, comment) => {
      del(w, comment);
      expect(detail(w, issue)).toMatchObject({
        comments: [{ body: "keep" }],
        updated_at: w.clock.now(),
      });
    });
  });

  it("comes back as it was when restored", async () => {
    await setUp((w, issue, comment) => {
      const before = detail(w, issue).comments;
      del(w, comment);
      w.clock.advance(3600);
      restore(w, comment);
      expect(detail(w, issue)).toMatchObject({ comments: before, updated_at: w.clock.now() });
    });
  });

  it("is removed for good when purged, with its changes, the issue's others kept", async () => {
    await setUp((w, issue, comment) => {
      del(w, comment);
      purge(w, comment);
      expect(stored(w)).toBe(1);
      expect(detail(w, issue).comments).toHaveLength(1);
      expect(
        w.sql.all("SELECT kind, comment_id FROM changes WHERE issue_id = ? ORDER BY id", issue),
      ).toEqual([
        { kind: "issue_created", comment_id: null },
        { kind: "comment_added", comment_id: comment - 1 },
      ]);
      expect(
        w.sql.one(
          "SELECT count(*) AS n FROM changesets s WHERE NOT EXISTS (SELECT 1 FROM changes c WHERE c.changeset_id = s.id)",
        ),
      ).toEqual({ n: 0 });
    });
  });

  it.each<[string, (w: Wired, issue: IssueId, comment: CommentId) => void, string, string]>([
    [
      "purging a live comment",
      (w, _i, c) => {
        purge(w, c);
      },
      "conflict",
      "Comment 2 is not deleted.",
    ],
    [
      "restoring a live comment",
      (w, _i, c) => {
        restore(w, c);
      },
      "conflict",
      "Comment 2 is not deleted.",
    ],
    [
      "deleting twice",
      (w, _i, c) => {
        del(w, c);
        del(w, c);
      },
      "conflict",
      "Comment 2 is already deleted.",
    ],
    [
      "a comment on a deleted issue",
      (w, i, c) => {
        w.c.get(issueTokens.deleteIssue).execute(i);
        del(w, c);
      },
      "conflict",
      "Issue 1 is deleted.",
    ],
    [
      "a missing comment",
      (w) => {
        del(w, 999 as CommentId);
      },
      "not_found",
      "Comment 999 does not exist.",
    ],
    [
      "purging a missing comment",
      (w) => {
        purge(w, 999 as CommentId);
      },
      "not_found",
      "Comment 999 does not exist.",
    ],
  ])("refuses %s, keeping both comments", async (_name, write, code, message) => {
    await setUp((w, issue, comment) => {
      expect(
        fails(() => {
          write(w, issue, comment);
        }),
      ).toMatchObject({ code, message });
      expect(stored(w)).toBe(2);
    });
  });
});

// The comment part of the Go app's TestDeleteRestoreChanges.
describe("comment history", () => {
  it("records deleting and restoring against the issue and comment", async () => {
    await setUp((w, issue, comment) => {
      del(w, comment);
      restore(w, comment);
      expect(
        w.sql.all(
          "SELECT s.op, c.kind, c.issue_id, c.comment_id FROM changes c JOIN changesets s ON s.id = c.changeset_id WHERE c.kind LIKE 'comment_%ed' AND c.kind != 'comment_added' ORDER BY c.id",
        ),
      ).toEqual([
        { op: "delete_comment", kind: "comment_deleted", issue_id: issue, comment_id: comment },
        { op: "restore_comment", kind: "comment_restored", issue_id: issue, comment_id: comment },
      ]);
    });
  });
});
