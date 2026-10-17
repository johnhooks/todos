import { applyView } from "../../../query/domain/apply-view";
import type { Page, View } from "../../../query/types";
import type { Zone } from "../../../shared/domain/zone";
import type { ProjectReader } from "../../domain/contracts/project-reader";
import { projectList } from "../../domain/project-list";
import type { ProjectView } from "../../types";

export class ListProjects {
  readonly #reader: ProjectReader;
  readonly #zone: Zone;

  constructor(reader: ProjectReader, zone: Zone) {
    this.#reader = reader;
    this.#zone = zone;
  }

  execute(view: View = {}): Page<ProjectView> {
    return this.#reader.list(applyView(view, projectList, this.#zone));
  }
}
