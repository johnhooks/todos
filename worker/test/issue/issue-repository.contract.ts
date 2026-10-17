import { expect } from "vitest";
import type { IssueRepository } from "../../src/issue/domain/contracts/issue-repository";
import { Issue } from "../../src/issue/domain/issue";
import type { IssueId, Timestamp } from "../../src/shared/types";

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
};
