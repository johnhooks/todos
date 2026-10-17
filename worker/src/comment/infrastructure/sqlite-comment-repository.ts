import type { Sql } from "../../shared/infrastructure/sql";
import type { CommentId, IssueId, Timestamp } from "../../shared/types";
import { Comment } from "../domain/comment";
import type { CommentRepository } from "../domain/contracts/comment-repository";

export class SqliteCommentRepository implements CommentRepository {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  add(issueId: IssueId, body: string, at: Timestamp): CommentId {
    return this.#sql.insert(
      "INSERT INTO comments (issue_id, body, created_at) VALUES (?, ?, ?) RETURNING id",
      issueId,
      body,
      at,
    ) as CommentId;
  }

  find(id: CommentId): Comment | null {
    const row = this.#sql.one<{ issue_id: number; deleted_at: string | null }>(
      "SELECT issue_id, deleted_at FROM comments WHERE id = ?",
      id,
    );
    return row === null
      ? null
      : new Comment({
          id,
          issueId: row.issue_id as IssueId,
          deletedAt: row.deleted_at as Timestamp | null,
        });
  }

  save(comment: Comment): void {
    this.#sql.run("UPDATE comments SET deleted_at = ? WHERE id = ?", comment.deletedAt, comment.id);
  }

  purge(comment: Comment): void {
    this.#sql.run("DELETE FROM comments WHERE id = ?", comment.id);
  }

  purgeIssues(issueIds: readonly IssueId[]): void {
    this.#sql.run(
      `DELETE FROM comments WHERE issue_id IN (SELECT value FROM json_each(?))`,
      JSON.stringify(issueIds),
    );
  }
}
