import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { ProjectId } from "../../../shared/types";
import type { ProjectRepository } from "../../domain/contracts/project-repository";

export class PurgeProject {
  readonly #projects: ProjectRepository;
  readonly #issues: IssueRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(
    projects: ProjectRepository,
    issues: IssueRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
  ) {
    this.#projects = projects;
    this.#issues = issues;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute removes a deleted project for good and takes it off its issues,
  // which keep everything else, their history included. Only the project's
  // own changes are erased.
  execute(id: ProjectId, meta: WriteMeta = {}): void {
    const checked = checkMeta(meta);
    this.#tx.run(() => {
      const project = this.#projects.find(id);
      if (project === null) {
        throw new NotFoundError(`Project ${id} does not exist.`);
      }
      project.assertDeleted();
      const now = this.#clock.now();
      const held = this.#issues.clearProject(id, now);
      this.#history.record(
        "purge_project",
        now,
        checked,
        held.map((issueId) => ({
          kind: "issue_updated",
          issueId,
          fields: { project_id: [id, null] },
        })),
      );
      this.#history.erase({ project: id });
      this.#projects.purge(project);
      this.#history.pruneEmpty();
    });
  }
}
