import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { ProjectId } from "../../../shared/types";
import type { ProjectReader } from "../../domain/contracts/project-reader";
import type { ProjectView } from "../../types";

export class GetProject {
  readonly #reader: ProjectReader;

  constructor(reader: ProjectReader) {
    this.#reader = reader;
  }

  execute(id: ProjectId): ProjectView {
    const project = this.#reader.get(id);
    if (project === null) {
      throw new NotFoundError(`Project ${id} does not exist.`);
    }
    return project;
  }
}
