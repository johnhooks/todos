import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import { ConflictError } from "../../../shared/domain/conflict-error";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { ProjectId } from "../../../shared/types";
import type { ProjectRepository } from "../../domain/contracts/project-repository";
import type { ProjectPatch } from "../../types";

export class UpdateProject {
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

  // execute returns whether anything changed; a patch that changes nothing
  // writes nothing. Its issues are untouched whatever its status.
  execute(id: ProjectId, patch: ProjectPatch, meta: WriteMeta = {}): boolean {
    const checked = checkMeta(meta);
    return this.#tx.run(() => {
      const project = this.#projects.find(id);
      if (project === null) {
        throw new NotFoundError(`Project ${id} does not exist.`);
      }
      const now = this.#clock.now();
      const change = project.update(patch, now);
      if (change === null) {
        return false;
      }
      // A deleted project keeps its name until it is purged, so a restore
      // cannot collide. Its own name in another case is no clash.
      const clash = this.#projects.findByName(change.project.name);
      if (clash !== null && clash.id !== id) {
        throw new ConflictError(
          clash.deleted
            ? `A deleted project is named "${clash.name}"; restore or purge it.`
            : `A project named "${clash.name}" already exists.`,
          "name",
        );
      }
      this.#projects.save(change.project);
      this.#history.record("update_project", now, checked, [
        { kind: "project_updated", projectId: id, fields: change.fields },
      ]);
      return true;
    });
  }
}
