import { expect } from "vitest";
import type { IssueRepository } from "../../src/issue/domain/contracts/issue-repository";
import { Issue } from "../../src/issue/domain/issue";
import type { IssueId, ProjectId, Timestamp } from "../../src/shared/types";

const t0 = "2026-10-14T09:00:00Z" as Timestamp;
const t1 = "2026-10-14T10:00:00Z" as Timestamp;

// The behaviour every IssueRepository must have. Each case gets a fresh, empty
// repository; the runners decide where it lives.
export const issueRepositoryContract: Record<string, (repo: IssueRepository) => void> = {
  "finds nothing for an unknown id": (repo) => {
    expect(repo.find(404 as IssueId)).toBeNull();
  },

  "gives each added issue a new id": (repo) => {
    const a = repo.add(Issue.draft({ title: "a" }, t0));
    const b = repo.add(Issue.draft({ title: "b" }, t0));
    expect(b.id).toBeGreaterThan(a.id);
  },

  "returns every field as it was added": (repo) => {
    const added = repo.add(
      Issue.draft(
        {
          title: "Review the plan",
          notes: "- [ ] read\n- [ ] reply",
          status: "waiting",
          priority: "urgent",
          waitingOn: "Sam",
          owedTo: "Ana",
          dueOn: "2026-10-20",
          snoozedUntil: "2026-10-16",
          source: "acme/repo#12",
        },
        t0,
      ),
    );
    expect(repo.find(added.id)).toEqual(added);
  },

  "saves an update": (repo) => {
    const added = repo.add(Issue.draft({ title: "a" }, t0));
    const change = added.update({ status: "done", priority: "low" }, t1);
    if (change === null) throw new Error("expected a change");
    repo.save(change.issue);
    expect(repo.find(added.id)).toMatchObject({
      status: "done",
      priority: "low",
      closedAt: t1,
      updatedAt: t1,
    });
  },

  "walks a sub-tree at any depth, deleted issues included": (repo) => {
    const a = repo.add(Issue.draft({ title: "a" }, t0)).id;
    const b = repo.add(Issue.draft({ title: "b", parentId: a }, t0)).id;
    const c = repo.add(Issue.draft({ title: "c", parentId: b }, t0)).id;
    repo.add(Issue.draft({ title: "other" }, t0));
    repo.markDeleted([b], t0, b);
    expect(repo.subtree(a)).toEqual([a, b, c]);
    expect(repo.subtree(c)).toEqual([c]);
  },

  "marks only live issues deleted, and restores only those deleted together": (repo) => {
    const a = repo.add(Issue.draft({ title: "a" }, t0)).id;
    const b = repo.add(Issue.draft({ title: "b", parentId: a }, t0)).id;
    const c = repo.add(Issue.draft({ title: "c", parentId: b }, t0)).id;
    expect(repo.markDeleted([c], t0, c)).toEqual([c]);
    expect(repo.markDeleted([a, b, c], t1, a)).toEqual([a, b]);
    expect([a, b, c].map((id) => repo.find(id)?.deletedAt)).toEqual([t1, t1, t0]);
    expect(repo.markRestored([a, b, c], a)).toEqual([a, b]);
    expect([a, b, c].map((id) => repo.find(id)?.deletedAt)).toEqual([null, null, t0]);
  },

  "purges issues for good, and gives their ids to no one": (repo) => {
    const a = repo.add(Issue.draft({ title: "a" }, t0)).id;
    const b = repo.add(Issue.draft({ title: "b", parentId: a }, t0)).id;
    const kept = repo.add(Issue.draft({ title: "kept" }, t0)).id;
    repo.purge([b, a]);
    expect([repo.find(a), repo.find(b)]).toEqual([null, null]);
    expect(repo.find(kept)?.title).toBe("kept");
    expect(repo.add(Issue.draft({ title: "next" }, t0)).id).toBeGreaterThan(kept);
  },

  "takes a project off every issue it held, deleted or not": (repo) => {
    const p = 2 as ProjectId;
    const a = repo.add(Issue.draft({ title: "a", projectId: p }, t0)).id;
    const b = repo.add(Issue.draft({ title: "b", projectId: p }, t0)).id;
    const other = repo.add(Issue.draft({ title: "other", projectId: 3 as ProjectId }, t0)).id;
    repo.markDeleted([b], t0, b);
    expect(repo.clearProject(p, t1)).toEqual([a, b]);
    expect([a, b, other].map((id) => [repo.find(id)?.projectId, repo.find(id)?.updatedAt])).toEqual(
      [
        [null, t1],
        [null, t1],
        [3, t0],
      ],
    );
  },
};
