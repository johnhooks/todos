import type { IssueId, LabelId } from "../../../shared/types";
import type { Label } from "../../types";

export interface LabelRepository {
  // findByName matches ignoring case.
  findByName(name: string): Label | null;
  create(name: string): Label;
  // attach and detach return whether the issue's labels changed.
  attach(issueId: IssueId, labelId: LabelId): boolean;
  detach(issueId: IssueId, labelId: LabelId): boolean;
  // purgeIssues takes the issues' labels off them, before they are purged;
  // the labels stay for later use.
  purgeIssues(issueIds: readonly IssueId[]): void;
}
