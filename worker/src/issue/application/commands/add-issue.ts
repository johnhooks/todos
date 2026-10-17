import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { ProjectRepository } from "../../../project/domain/contracts/project-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { InvalidError } from "../../../shared/domain/invalid-error";
import type { IssueId } from "../../../shared/types";
import type { IssueRepository } from "../../domain/contracts/issue-repository";
import { Issue } from "../../domain/issue";
import type { NewIssue } from "../../types";

export class AddIssue {
  readonly #issues: IssueRepository;
  readonly #projects: ProjectRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(
    issues: IssueRepository,
    projects: ProjectRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
  ) {
    this.#issues = issues;
    this.#projects = projects;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  execute(input: NewIssue, meta: WriteMeta = {}): IssueId {
    const checked = checkMeta(meta);
    return this.#tx.run(() => {
      const now = this.#clock.now();
      let projectId = input.projectId;
      if (input.parentId != null) {
        const parent = this.#issues.find(input.parentId);
        if (parent === null) {
          throw new InvalidError("parent_id", `Parent issue ${input.parentId} does not exist.`);
        }
        parent.assertLive();
        // A new sub-issue takes its parent's project unless it names one, or
        // names none with null.
        if (projectId === undefined) {
          projectId = parent.projectId;
        }
      }
      if (projectId != null) {
        const project = this.#projects.find(projectId);
        if (project === null) {
          throw new InvalidError("project_id", `Project ${projectId} does not exist.`);
        }
        project.assertLive();
      }
      const issue = this.#issues.add(Issue.draft({ ...input, projectId: projectId ?? null }, now));
      this.#history.record("add_issue", now, checked, [
        { kind: "issue_created", issueId: issue.id, fields: issue.createdFields() },
      ]);
      return issue.id;
    });
  }
}
