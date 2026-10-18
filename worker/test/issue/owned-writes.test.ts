import { describe, expect, it } from "vitest";
import { commentTokens } from "../../src/comment/tokens";
import type { WriteMeta } from "../../src/history/types";
import { issueTokens } from "../../src/issue/tokens";
import { labelTokens } from "../../src/label/tokens";
import { linkTokens } from "../../src/link/tokens";
import type { CommentId, IssueId } from "../../src/shared/types";
import { inContainer, type Wired } from "../support/container";
import { fails } from "../support/errors";
import { changesetCount } from "../support/rows";

// The writes to what an issue owns: its labels, links and comments. Each
// loads and saves the issue itself, so these pin, across all of them, what
// each refuses first and when it moves the issue's updated time.

const badMeta: WriteMeta = { reason: "a\nb" };
const missing = 999 as IssueId;

// setUp adds a live issue with a link and the label review, and a deleted
// one, then moves the clock on an hour.
function setUp<T>(fn: (w: Wired, live: IssueId, deleted: IssueId) => T): Promise<T> {
  return inContainer((w) => {
    const add = w.c.get(issueTokens.addIssue);
    const live = add.execute({ title: "live", links: ["https://github.com/acme/repo/pull/12"] });
    w.c.get(labelTokens.addLabel).execute(live, "review");
    const deleted = add.execute({ title: "deleted" });
    w.c.get(issueTokens.deleteIssue).execute(deleted);
    w.clock.advance(3600);
    return fn(w, live, deleted);
  });
}

// refusals runs each attempt in turn and returns what each was refused with.
// Each attempt fixes one more fault than the one before.
function refusals(attempts: (() => unknown)[]): string[] {
  return attempts.map((attempt) => {
    const err = fails(attempt);
    return `${err.code} ${err.field ?? "-"}`;
  });
}

describe("what an issue's writes refuse first", () => {
  it("adding a label: the reason, the name, then the issue", async () => {
    await setUp((w, _live, deleted) => {
      const add = w.c.get(labelTokens.addLabel);
      expect(
        refusals([
          () => add.execute(missing, " ", badMeta),
          () => add.execute(missing, " "),
          () => add.execute(missing, "x"),
          () => add.execute(deleted, "x"),
        ]),
      ).toEqual(["invalid reason", "invalid label", "not_found -", "conflict -"]);
    });
  });

  it("removing a label: the reason, the name, the issue, then the label", async () => {
    await setUp((w, live, deleted) => {
      const remove = w.c.get(labelTokens.removeLabel);
      expect(
        refusals([
          () => remove.execute(missing, " ", badMeta),
          () => remove.execute(missing, " "),
          () => remove.execute(missing, "nope"),
          () => remove.execute(deleted, "nope"),
          () => remove.execute(live, "nope"),
        ]),
      ).toEqual(["invalid reason", "invalid label", "not_found -", "conflict -", "not_found -"]);
    });
  });

  it("adding a link: the reason, the issue, the link, then a second link to it", async () => {
    await setUp((w, live, deleted) => {
      const add = w.c.get(linkTokens.addLink);
      expect(
        refusals([
          () => add.execute(missing, "see the thing", badMeta),
          () => add.execute(missing, "see the thing"),
          () => add.execute(deleted, "see the thing"),
          () => add.execute(live, "see the thing"),
          () => add.execute(live, "https://github.com/acme/repo/pull/12"),
        ]),
      ).toEqual(["invalid reason", "not_found -", "conflict -", "invalid url", "conflict url"]);
    });
  });

  it("removing a link: the reason, the issue, then the link", async () => {
    await setUp((w, live, deleted) => {
      const remove = w.c.get(linkTokens.removeLink);
      expect(
        refusals([
          () => remove.execute(missing, "nope", badMeta),
          () => remove.execute(missing, "nope"),
          () => remove.execute(deleted, "nope"),
          () => remove.execute(live, "nope"),
        ]),
      ).toEqual(["invalid reason", "not_found -", "conflict -", "not_found -"]);
    });
  });

  it("adding a comment: the reason, the body, then the issue", async () => {
    await setUp((w, _live, deleted) => {
      const add = w.c.get(commentTokens.addComment);
      expect(
        refusals([
          () => add.execute(missing, " ", badMeta),
          () => add.execute(missing, " "),
          () => add.execute(missing, "note"),
          () => add.execute(deleted, "note"),
        ]),
      ).toEqual(["invalid reason", "invalid body", "not_found -", "conflict -"]);
    });
  });

  const commentWrites = {
    deleteComment: (w: Wired, id: CommentId, meta?: WriteMeta) =>
      w.c.get(commentTokens.deleteComment).execute(id, meta),
    restoreComment: (w: Wired, id: CommentId, meta?: WriteMeta) =>
      w.c.get(commentTokens.restoreComment).execute(id, meta),
    purgeComment: (w: Wired, id: CommentId, meta?: WriteMeta) => {
      w.c.get(commentTokens.purgeComment).execute(id, meta);
    },
  };

  it.each(Object.keys(commentWrites) as (keyof typeof commentWrites)[])(
    "%s: the reason, the comment, its issue, then the comment's state",
    async (command) => {
      await setUp((w, live) => {
        const run = (id: CommentId, meta: WriteMeta = {}) => {
          commentWrites[command](w, id, meta);
        };
        const comment = w.c.get(commentTokens.addComment).execute(live, "note");
        // Deleting wants a live comment; restoring and purging a deleted one.
        // Either way the comment is in the wrong state, under a deleted issue.
        if (command === "deleteComment") w.c.get(commentTokens.deleteComment).execute(comment);
        w.c.get(issueTokens.deleteIssue).execute(live);
        const attempts = [
          () => {
            run(999 as CommentId, badMeta);
          },
          () => {
            run(999 as CommentId);
          },
          () => {
            run(comment);
          },
          () => {
            w.c.get(issueTokens.restoreIssue).execute(live);
            run(comment);
          },
        ];
        expect(refusals(attempts)).toEqual([
          "invalid reason",
          "not_found -",
          "conflict -",
          "conflict -",
        ]);
        expect(
          fails(() => {
            run(comment);
          }).message,
        ).toMatch(/^Comment \d+ is (already|not) deleted\.$/);
      });
    },
  );
});

describe("when an issue's writes move its updated time", () => {
  it("adding a label it has, or removing one it lacks, moves nothing and records nothing", async () => {
    await setUp((w, live) => {
      const add = w.c.get(issueTokens.addIssue);
      w.c.get(labelTokens.addLabel).execute(add.execute({ title: "holder" }), "spare");
      const before = [
        w.c.get(issueTokens.getIssue).execute(live).updated_at,
        changesetCount(w.sql),
      ];
      w.clock.advance(60);
      expect(w.c.get(labelTokens.addLabel).execute(live, "Review")).toBe(false);
      expect(w.c.get(labelTokens.removeLabel).execute(live, "spare")).toBe(false);
      expect([
        w.c.get(issueTokens.getIssue).execute(live).updated_at,
        changesetCount(w.sql),
      ]).toEqual(before);
    });
  });

  it("purging a comment moves it, and records no changeset", async () => {
    await setUp((w, live) => {
      const comment = w.c.get(commentTokens.addComment).execute(live, "note");
      w.c.get(commentTokens.deleteComment).execute(comment);
      w.clock.advance(60);
      w.c.get(commentTokens.purgeComment).execute(comment);
      expect(w.c.get(issueTokens.getIssue).execute(live).updated_at).toBe(w.clock.now());
      expect(w.sql.all("SELECT id FROM changesets WHERE op = 'purge_comment'")).toEqual([]);
    });
  });
});
