import type { CommentId, IssueId, Timestamp } from "../../../shared/types";
import type { Comment } from "../comment";

export interface CommentRepository {
  add(issueId: IssueId, body: string, at: Timestamp): CommentId;
  // find returns the comment, deleted or not, or null when none has the id.
  find(id: CommentId): Comment | null;
  save(comment: Comment): void;
  purge(comment: Comment): void;
  // purgeIssues removes what belongs to the issues, before they are purged.
  purgeIssues(issueIds: readonly IssueId[]): void;
}
