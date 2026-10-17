import type { CommentId, IssueId, Timestamp } from "../../../shared/types";

export interface CommentRepository {
  add(issueId: IssueId, body: string, at: Timestamp): CommentId;
}
