import type { IssueStatus } from "../issue/types";

// RelationSide is a relation as seen from one of its issues.
export type RelationSide = "blocks" | "blocked_by" | "related" | "duplicate_of" | "duplicated_by";

// StoredKind is a relation's one stored spelling: from blocks to, from
// duplicates to, or a related pair with the lower id first.
export type StoredKind = "blocks" | "related" | "duplicate";

export interface RelationView {
  readonly kind: RelationSide;
  readonly issue_id: number;
  readonly title: string;
  readonly status: IssueStatus;
}
