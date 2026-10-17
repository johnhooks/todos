import { beforeEach, describe, expect, it } from "vitest";
import { AddIssue } from "../../src/issue/application/commands/add-issue";
import { Project } from "../../src/project/domain/project";
import { ConflictError } from "../../src/shared/domain/conflict-error";
import { InvalidError } from "../../src/shared/domain/invalid-error";
import type { IssueId } from "../../src/shared/types";
import { FrozenClock } from "../support/frozen-clock";
import { ImmediateTransaction } from "../support/immediate-transaction";
import { InMemoryIssueRepository } from "../support/in-memory-issue-repository";
import { InMemoryProjectRepository } from "../support/in-memory-project-repository";
import { RecordingHistory } from "../support/recording-history";

// AddIssue through its ports, with no storage: the rules that span records,
// such as a sub-issue taking its parent's project, and what history records.
describe("AddIssue", () => {
  let issues: InMemoryIssueRepository;
  let projects: InMemoryProjectRepository;
  let history: RecordingHistory;
  let clock: FrozenClock;
  let add: AddIssue;

  beforeEach(() => {
    issues = new InMemoryIssueRepository();
    projects = new InMemoryProjectRepository();
    history = new RecordingHistory();
    clock = new FrozenClock();
    add = new AddIssue(issues, projects, history, new ImmediateTransaction(), clock);
  });

  it("records one changeset with every field set", () => {
    const id = add.execute(
      { title: "Write the plan", priority: "high" },
      { via: "mcp /repo", reason: " asked " },
    );
    expect(history.changesets).toEqual([
      {
        op: "add_issue",
        at: "2026-10-14T09:00:00Z",
        meta: { via: "mcp /repo", reason: "asked" },
        changes: [
          {
            kind: "issue_created",
            issueId: id,
            fields: {
              title: [null, "Write the plan"],
              status: [null, "open"],
              priority: [null, "high"],
            },
          },
        ],
      },
    ]);
  });

  it("gives a sub-issue its parent's project unless it names one", () => {
    const project = projects.add(Project.draft({ name: "Launch" }, clock.now()));
    const parent = add.execute({ title: "parent", projectId: project.id });
    const child = add.execute({ title: "child", parentId: parent });
    const loose = add.execute({ title: "loose", parentId: parent, projectId: null });
    expect(issues.find(child)?.projectId).toBe(project.id);
    expect(issues.find(loose)?.projectId).toBeNull();
  });

  it("rejects a missing parent before writing anything", () => {
    expect(() => add.execute({ title: "x", parentId: 9 as IssueId })).toThrow(InvalidError);
    expect(history.changesets).toEqual([]);
  });

  it("rejects a deleted parent", () => {
    const parent = add.execute({ title: "parent" });
    issues.markDeleted(parent, clock.now());
    expect(() => add.execute({ title: "x", parentId: parent })).toThrow(ConflictError);
  });
});
