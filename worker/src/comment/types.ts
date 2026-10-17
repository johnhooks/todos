import type { CommentId, IssueId, Timestamp } from "../shared/types";

export interface CommentState {
  readonly id: CommentId;
  readonly issueId: IssueId;
  readonly deletedAt: Timestamp | null;
}
