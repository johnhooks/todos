import type { CommentId, IssueId, ProjectId } from "../shared/types";

export type ChangeKind =
  | "issue_created"
  | "issue_updated"
  | "issue_deleted"
  | "issue_restored"
  | "label_added"
  | "label_removed"
  | "link_added"
  | "link_removed"
  | "comment_added"
  | "comment_deleted"
  | "comment_restored"
  | "relation_added"
  | "relation_removed"
  | "project_created"
  | "project_updated"
  | "project_deleted"
  | "project_restored";

export type FieldValue = string | number | null;

// A field's value before and after; null means empty.
export type FieldDiff = readonly [before: FieldValue, after: FieldValue];

export type FieldDiffs = Readonly<Record<string, FieldDiff>>;

export interface Change {
  readonly kind: ChangeKind;
  readonly issueId?: IssueId;
  readonly projectId?: ProjectId;
  readonly commentId?: CommentId;
  readonly relatedId?: IssueId;
  readonly fields?: FieldDiffs;
}

// Erasure is what a purge erases the changes of: removed issues, also as a
// relation's other end; one comment; or a project's own changes, which its
// issues' changes are not.
export type Erasure =
  | { readonly issues: readonly IssueId[] }
  | { readonly comment: CommentId }
  | { readonly project: ProjectId };

// Where a write came from, such as `mcp` and a session's directory, and why.
// Both are stored on the write's changeset.
export interface WriteMeta {
  readonly via?: string | null;
  readonly reason?: string | null;
}

export interface CheckedMeta {
  readonly via: string | null;
  readonly reason: string | null;
}

export interface ChangeView {
  readonly kind: ChangeKind;
  readonly issue_id: number | null;
  readonly project_id: number | null;
  readonly comment_id: number | null;
  readonly related_id: number | null;
  readonly fields: FieldDiffs;
}

export interface ChangesetView {
  readonly id: number;
  readonly at: string;
  readonly op: string;
  readonly via: string | null;
  readonly reason: string | null;
  readonly changes: readonly ChangeView[];
}
