import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { HistoryReader } from "../../domain/contracts/history-reader";
import type { ChangesetView } from "../../types";

export class GetIssueHistory {
  readonly #reader: HistoryReader;

  constructor(reader: HistoryReader) {
    this.#reader = reader;
  }

  execute(id: IssueId): ChangesetView[] {
    const history = this.#reader.forIssue(id);
    if (history === null) {
      throw new NotFoundError(`Issue ${id} does not exist.`);
    }
    return history;
  }
}
