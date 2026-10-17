import { paging } from "../../../shared/domain/page";
import type { Page } from "../../../shared/types";
import type { ProjectReader } from "../../domain/contracts/project-reader";
import { parseProjectStatus } from "../../domain/project-status";
import type { ProjectView } from "../../types";

export interface ListProjectsInput {
  readonly status?: readonly string[];
  readonly page?: number;
  readonly perPage?: number;
}

export class ListProjects {
  readonly #reader: ProjectReader;

  constructor(reader: ProjectReader) {
    this.#reader = reader;
  }

  execute(input: ListProjectsInput = {}): Page<ProjectView> {
    return this.#reader.list({
      statuses: (input.status ?? ["active", "paused"]).map(parseProjectStatus),
      paging: paging(input.page, input.perPage),
    });
  }
}
