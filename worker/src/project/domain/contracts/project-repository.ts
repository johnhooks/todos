import type { ProjectId } from "../../../shared/types";
import type { ProjectData } from "../../types";
import type { Project } from "../project";

export interface ProjectRepository {
  // find returns the project, deleted or not, or null when none has the id.
  find(id: ProjectId): Project | null;
  // findByName matches ignoring case, deleted projects included, since a
  // deleted project keeps its name until it is purged.
  findByName(name: string): Project | null;
  add(data: ProjectData): Project;
  save(project: Project): void;
  purge(project: Project): void;
}
