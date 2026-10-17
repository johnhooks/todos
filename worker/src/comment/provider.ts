import { historyTokens } from "../history/tokens";
import { issueTokens } from "../issue/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddComment } from "./application/commands/add-comment";
import { SqliteCommentRepository } from "./infrastructure/sqlite-comment-repository";
import { commentTokens } from "./tokens";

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
