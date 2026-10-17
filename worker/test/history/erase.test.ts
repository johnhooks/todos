import { describe, expect, it } from "vitest";
import { SqliteHistory } from "../../src/history/infrastructure/sqlite-history";
import type { Change } from "../../src/history/types";
import { Sql } from "../../src/shared/infrastructure/sql";
import type { CommentId, IssueId, ProjectId, Timestamp } from "../../src/shared/types";
import { inStorage } from "../support/storage";

const at = "2026-10-14T09:00:00Z" as Timestamp;
const none = { via: null, reason: null };
const issue = (n: number) => n as IssueId;

// withHistory records each write as one changeset, then hands over the
// history and a reader of what is left as "changeset kind issue".
function withHistory(writes: Change[][], fn: (h: SqliteHistory, left: () => string[]) => void) {
  return inStorage((storage) => {
    const sql = new Sql(storage.sql);
    const h = new SqliteHistory(sql);
    writes.forEach((changes, i) => {
      h.record(`write_${String(i + 1)}`, at, none, changes);
    });
    fn(h, () =>
      sql
        .all<{ op: string; kind: string | null; issue_id: number | null }>(
          `SELECT s.op, c.kind, c.issue_id FROM changesets s LEFT JOIN changes c ON c.changeset_id = s.id
           ORDER BY s.id, c.id`,
        )
        .map((r) => `${r.op} ${String(r.kind)} ${String(r.issue_id)}`),
    );
  });
}

describe("erasing history", () => {
  it("removes removed issues' changes, also as a relation's other end", async () => {
    await withHistory(
      [
        [{ kind: "issue_created", issueId: issue(1) }],
        [{ kind: "issue_created", issueId: issue(2) }],
        [
          { kind: "relation_added", issueId: issue(1), relatedId: issue(2) },
          { kind: "relation_added", issueId: issue(2), relatedId: issue(1) },
        ],
        [{ kind: "comment_added", issueId: issue(1), commentId: 5 as CommentId }],
      ],
      (h, left) => {
        h.erase({ issues: [issue(1)] });
        expect(left()).toEqual([
          "write_1 null null",
          "write_2 issue_created 2",
          "write_3 null null",
          "write_4 null null",
        ]);
        h.pruneEmpty();
        expect(left()).toEqual(["write_2 issue_created 2"]);
      },
    );
  });

  it("binds a sub-tree of any size as one value", async () => {
    const ids = Array.from({ length: 250 }, (_, i) => issue(i + 1));
    await withHistory(
      [
        [
          ...ids.map((id) => ({ kind: "issue_created" as const, issueId: id })),
          { kind: "issue_created", issueId: issue(999) },
        ],
      ],
      (h, left) => {
        h.erase({ issues: ids });
        h.pruneEmpty();
        expect(left()).toEqual(["write_1 issue_created 999"]);
      },
    );
  });

  it("removes one comment's changes and keeps the issue's others", async () => {
    await withHistory(
      [
        [{ kind: "comment_added", issueId: issue(1), commentId: 5 as CommentId }],
        [{ kind: "comment_added", issueId: issue(1), commentId: 6 as CommentId }],
        [{ kind: "comment_deleted", issueId: issue(1), commentId: 5 as CommentId }],
      ],
      (h, left) => {
        h.erase({ comment: 5 as CommentId });
        h.pruneEmpty();
        expect(left()).toEqual(["write_2 comment_added 1"]);
      },
    );
  });

  it("removes a project's own changes and keeps its issues'", async () => {
    await withHistory(
      [
        [{ kind: "project_created", projectId: 2 as ProjectId }],
        [{ kind: "issue_created", issueId: issue(4), fields: { project_id: [null, 2] } }],
        [{ kind: "project_deleted", projectId: 2 as ProjectId }],
      ],
      (h, left) => {
        h.erase({ project: 2 as ProjectId });
        h.pruneEmpty();
        expect(left()).toEqual(["write_2 issue_created 4"]);
      },
    );
  });
});
