import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { ProjectReader } from "../../domain/contracts/project-reader";
import type { ProjectView } from "../../types";

export class ProjectByName {
  readonly #reader: ProjectReader;

  constructor(reader: ProjectReader) {
    this.#reader = reader;
  }

  // execute finds a live or deleted project by its name, ignoring ASCII case.
  // Names are unique across both, so there is at most one.
  execute(name: string): ProjectView {
    const wanted = name.trim();
    const project = this.#reader.byName(wanted);
    if (project === null) {
      throw new NotFoundError(`Project ${JSON.stringify(wanted)} does not exist.`);
    }
    return project;
  }
}
