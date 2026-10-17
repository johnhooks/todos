import type { Page, ProjectId } from "../../../shared/types";
import type { ProjectListQuery, ProjectView } from "../../types";

export interface ProjectReader {
  // get returns the project, deleted or not, or null when none has the id.
  get(id: ProjectId): ProjectView | null;
  list(query: ProjectListQuery): Page<ProjectView>;
}
