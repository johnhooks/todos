import type { Sql } from "../../shared/infrastructure/sql";
import type { CommentId, IssueId, Timestamp } from "../../shared/types";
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
}
