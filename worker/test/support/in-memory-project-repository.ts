import type { ProjectRepository } from "../../src/project/domain/contracts/project-repository";
import { Project } from "../../src/project/domain/project";
import type { ProjectData, ProjectState } from "../../src/project/types";
import type { ProjectId } from "../../src/shared/types";

export class InMemoryProjectRepository implements ProjectRepository {
  readonly #rows = new Map<ProjectId, ProjectState>();
  #next = 1;

  find(id: ProjectId): Project | null {
    const row = this.#rows.get(id);
    return row === undefined ? null : Project.fromState(row);
  }

  findByName(name: string): Project | null {
    const key = name.toLowerCase();
    const row = [...this.#rows.values()].find((r) => r.name.toLowerCase() === key);
    return row === undefined ? null : Project.fromState(row);
  }

  add(data: ProjectData): Project {
    const state = { ...data, id: this.#next++ as ProjectId };
    this.#rows.set(state.id, state);
    return Project.fromState(state);
  }

  save(project: Project): void {
    this.#rows.set(project.id, {
      id: project.id,
      name: project.name,
      description: project.description,
      status: project.status,
      targetOn: project.targetOn,
      createdAt: project.createdAt,
      updatedAt: project.updatedAt,
      closedAt: project.closedAt,
      deletedAt: project.deletedAt,
    });
  }

  purge(project: Project): void {
    this.#rows.delete(project.id);
  }
}
