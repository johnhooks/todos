import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { ProjectRepository } from "../../../project/domain/contracts/project-repository";
import { applyView } from "../../../query/domain/apply-view";
import type { Page, View } from "../../../query/types";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { Zone } from "../../../shared/domain/zone";
import type { IssueId, ProjectId } from "../../../shared/types";
import type { HistoryReader } from "../../domain/contracts/history-reader";
import { historyList } from "../../domain/history-list";
import type { ChangesetView } from "../../types";

export class ListHistory {
  readonly #reader: HistoryReader;
  readonly #issues: IssueRepository;
  readonly #projects: ProjectRepository;
  readonly #zone: Zone;

  constructor(
    reader: HistoryReader,
    issues: IssueRepository,
    projects: ProjectRepository,
    zone: Zone,
  ) {
    this.#reader = reader;
    this.#issues = issues;
    this.#projects = projects;
    this.#zone = zone;
  }

  // execute refuses history of an issue or project that never existed, which
  // would otherwise read as one with no history. A deleted one still has its.
  execute(view: View = {}): Page<ChangesetView> {
    const applied = applyView(view, historyList, this.#zone);
    for (const f of applied.filters) {
      const id = f.values[0];
      if (typeof id !== "number") continue;
      if (f.field === "issue_id" && this.#issues.find(id as IssueId) === null) {
        throw new NotFoundError(`Issue ${id} does not exist.`);
      }
      if (f.field === "project_id" && this.#projects.find(id as ProjectId) === null) {
        throw new NotFoundError(`Project ${id} does not exist.`);
      }
    }
    return this.#reader.list(applied);
  }
}
