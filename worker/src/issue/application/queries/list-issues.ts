import type { Clock } from "../../../shared/domain/contracts/clock";
import { paging } from "../../../shared/domain/page";
import type { Page, ProjectId } from "../../../shared/types";
import type { IssueReader } from "../../domain/contracts/issue-reader";
import { parseIssueStatus } from "../../domain/status";
import type { IssueSummaryView } from "../../types";

export interface ListIssuesInput {
  readonly status?: readonly string[];
  readonly projectId?: ProjectId | null;
  readonly page?: number;
  readonly perPage?: number;
}

export class ListIssues {
  readonly #reader: IssueReader;
  readonly #clock: Clock;

  constructor(reader: IssueReader, clock: Clock) {
    this.#reader = reader;
    this.#clock = clock;
  }

  execute(input: ListIssuesInput = {}): Page<IssueSummaryView> {
    const statuses = (input.status ?? ["open", "waiting"]).map(parseIssueStatus);
    return this.#reader.list({
      statuses,
      projectId: input.projectId ?? null,
      paging: paging(input.page, input.perPage),
      // UTC until the owner's time zone is a setting; the Go CLI used the
      // machine's local date.
      today: this.#clock.now().slice(0, 10),
    });
  }
}
