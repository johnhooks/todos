import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { LinkRepository } from "../../../link/domain/contracts/link-repository";
import { linkAdded } from "../../../link/domain/link-changes";
import { linkInput } from "../../../link/domain/link-input";
import type { HomeDir, ParsedLink } from "../../../link/types";
import type { ProjectRepository } from "../../../project/domain/contracts/project-repository";
import { ConflictError } from "../../../shared/domain/conflict-error";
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

  readonly #links: LinkRepository;
  readonly #home: HomeDir;

  constructor(
    issues: IssueRepository,
    projects: ProjectRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
    links: LinkRepository,
    home: HomeDir,
  ) {
    this.#issues = issues;
    this.#projects = projects;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
    this.#links = links;
    this.#home = home;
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
      const draft = Issue.draft({ ...input, projectId: projectId ?? null }, now);
      const links = this.#parseLinks(input.links ?? []);
      const issue = this.#issues.add(draft);
      const added = links.map((l) => linkAdded(issue.id, this.#links.add(issue.id, l, now)));
      this.#history.record("add_issue", now, checked, [
        { kind: "issue_created", issueId: issue.id, fields: issue.createdFields() },
        ...added,
      ]);
      return issue.id;
    });
  }

  // Two links to one thing are caught before the issue is stored, so the
  // message names no issue that never existed.
  #parseLinks(inputs: readonly string[]): ParsedLink[] {
    const seen = new Set<string>();
    return inputs.map((input) => {
      const parsed = linkInput(input, this.#home);
      if (seen.has(parsed.ref)) {
        throw new ConflictError(`Two links name ${parsed.ref}.`, "url");
      }
      seen.add(parsed.ref);
      return parsed;
    });
  }
}
