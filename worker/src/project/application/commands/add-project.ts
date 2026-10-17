import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import { ConflictError } from "../../../shared/domain/conflict-error";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import type { ProjectId } from "../../../shared/types";
import type { ProjectRepository } from "../../domain/contracts/project-repository";
import { Project } from "../../domain/project";
import type { NewProject } from "../../types";

export class AddProject {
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

  execute(input: NewProject, meta: WriteMeta = {}): ProjectId {
    const checked = checkMeta(meta);
    return this.#tx.run(() => {
      const now = this.#clock.now();
      const data = Project.draft(input, now);
      // Checked here for a message that names the clash; the unique index
      // still guarantees it.
      const existing = this.#projects.findByName(data.name);
      if (existing?.deleted) {
        throw new ConflictError(
          `A deleted project is named "${existing.name}"; restore or purge it.`,
          "name",
        );
      }
      if (existing !== null) {
        throw new ConflictError(`A project named "${existing.name}" already exists.`, "name");
      }
      const project = this.#projects.add(data);
      this.#history.record("add_project", now, checked, [
        { kind: "project_created", projectId: project.id, fields: project.createdFields() },
      ]);
      return project.id;
    });
  }
}
