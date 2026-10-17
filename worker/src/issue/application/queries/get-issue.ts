import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { IssueReader } from "../../domain/contracts/issue-reader";
import type { IssueDetailView } from "../../types";

export class GetIssue {
  readonly #reader: IssueReader;

  constructor(reader: IssueReader) {
    this.#reader = reader;
  }

  execute(id: IssueId): IssueDetailView {
    const issue = this.#reader.get(id);
    if (issue === null) {
      throw new NotFoundError(`Issue ${id} does not exist.`);
    }
    return issue;
  }
}
