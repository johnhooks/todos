import { historyTokens } from "../history/provider";
import { issueTokens } from "../issue/provider";
import type { Container } from "../shared/infrastructure/container";
import { Token } from "../shared/infrastructure/token";
import { sharedTokens } from "../shared/provider";
import { AddComment } from "./application/commands/add-comment";
import type { CommentRepository } from "./domain/contracts/comment-repository";
import { SqliteCommentRepository } from "./infrastructure/sqlite-comment-repository";

export const commentTokens = {
  repository: new Token<CommentRepository>("comment.CommentRepository"),
  addComment: new Token<AddComment>("comment.AddComment"),
};

export function registerComments(c: Container): void {
  c.singleton(
    commentTokens.repository,
    (c) => new SqliteCommentRepository(c.get(sharedTokens.sql)),
  ).singleton(
    commentTokens.addComment,
    (c) =>
      new AddComment(
        c.get(commentTokens.repository),
        c.get(issueTokens.repository),
        c.get(historyTokens.history),
        c.get(sharedTokens.transaction),
        c.get(sharedTokens.clock),
      ),
  );
}
