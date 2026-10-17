import type { AppliedView, Page } from "../../../query/types";
import type { ProjectId } from "../../../shared/types";
import type { ProjectView } from "../../types";

export interface ProjectReader {
  // get returns the project, deleted or not, or null when none has the id.
  get(id: ProjectId): ProjectView | null;
  // byName matches ignoring ASCII case, deleted projects included.
  byName(name: string): ProjectView | null;
  list(view: AppliedView): Page<ProjectView>;
}
