import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { ProjectId } from "../../../shared/types";
import type { ProjectRepository } from "../../domain/contracts/project-repository";

export class RestoreProject {
  readonly #projects: ProjectRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(projects: ProjectRepository, history: History, tx: Transaction, clock: Clock) {
    this.#projects = projects;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute shows a deleted project again, as it was.
  execute(id: ProjectId, meta: WriteMeta = {}): void {
    const checked = checkMeta(meta);
    this.#tx.run(() => {
      const project = this.#projects.find(id);
      if (project === null) {
        throw new NotFoundError(`Project ${id} does not exist.`);
      }
      const now = this.#clock.now();
      this.#projects.save(project.restore());
      this.#history.record("restore_project", now, checked, [
        { kind: "project_restored", projectId: id },
      ]);
    });
  }
}
