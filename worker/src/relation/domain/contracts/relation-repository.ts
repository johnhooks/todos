import type { IssueId, Timestamp } from "../../../shared/types";
import type { Relation } from "../relation";

export interface RelationRepository {
  // between returns the relation two issues have, given in either order.
  between(a: IssueId, b: IssueId): Relation | null;
  // duplicateOf returns the issue id is a duplicate of, or null.
  duplicateOf(id: IssueId): IssueId | null;
  hasDuplicates(id: IssueId): boolean;
  // reaches says whether from blocks to through stored blocks relations,
  // whatever the issues' status or deletion.
  reaches(from: IssueId, to: IssueId): boolean;
  add(relation: Relation, at: Timestamp): void;
  remove(relation: Relation): void;
  // purgeIssues removes what belongs to the issues, before they are purged.
  purgeIssues(issueIds: readonly IssueId[]): void;
}
