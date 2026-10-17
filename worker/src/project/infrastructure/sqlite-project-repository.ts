import type { Sql } from "../../shared/infrastructure/sql";
import type { ProjectId, Timestamp } from "../../shared/types";
import type { ProjectRepository } from "../domain/contracts/project-repository";
import { Project } from "../domain/project";
import type { ProjectData, ProjectStatus } from "../types";

interface ProjectRow extends Record<string, SqlStorageValue> {
  id: number;
  name: string;
  description: string;
  status: string;
  target_on: string | null;
  created_at: string;
  updated_at: string;
  closed_at: string | null;
  deleted_at: string | null;
}

export class SqliteProjectRepository implements ProjectRepository {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  find(id: ProjectId): Project | null {
    return toProject(this.#sql.one<ProjectRow>("SELECT * FROM projects WHERE id = ?", id));
  }

  // name has NOCASE collation, so = ignores ASCII case.
  findByName(name: string): Project | null {
    return toProject(this.#sql.one<ProjectRow>("SELECT * FROM projects WHERE name = ?", name));
  }

  add(d: ProjectData): Project {
    const id = this.#sql.insert(
      `INSERT INTO projects (name, description, status, target_on, created_at, updated_at, closed_at, deleted_at)
       VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
      d.name,
      d.description,
      d.status,
      d.targetOn,
      d.createdAt,
      d.updatedAt,
      d.closedAt,
      d.deletedAt,
    );
    return Project.fromState({ ...d, id: id as ProjectId });
  }

  save(p: Project): void {
    this.#sql.run(
      `UPDATE projects SET name = ?, description = ?, status = ?, target_on = ?, updated_at = ?,
                           closed_at = ?, deleted_at = ?
       WHERE id = ?`,
      p.name,
      p.description,
      p.status,
      p.targetOn,
      p.updatedAt,
      p.closedAt,
      p.deletedAt,
      p.id,
    );
  }

  purge(p: Project): void {
    this.#sql.run("DELETE FROM projects WHERE id = ?", p.id);
  }
}

function toProject(r: ProjectRow | null): Project | null {
  if (r === null) {
    return null;
  }
  return Project.fromState({
    id: r.id as ProjectId,
    name: r.name,
    description: r.description,
    status: r.status as ProjectStatus,
    targetOn: r.target_on,
    createdAt: r.created_at as Timestamp,
    updatedAt: r.updated_at as Timestamp,
    closedAt: r.closed_at as Timestamp | null,
    deletedAt: r.deleted_at as Timestamp | null,
  });
}
