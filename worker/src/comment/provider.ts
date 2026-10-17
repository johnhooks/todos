import { historyTokens } from "../history/tokens";
import { issueTokens } from "../issue/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddComment } from "./application/commands/add-comment";
import { DeleteComment } from "./application/commands/delete-comment";
import { PurgeComment } from "./application/commands/purge-comment";
import { RestoreComment } from "./application/commands/restore-comment";
import { SqliteCommentRepository } from "./infrastructure/sqlite-comment-repository";
import { commentTokens } from "./tokens";

export function registerComments(c: Container): void {
  const deps = (c: Container) =>
    [
      c.get(commentTokens.repository),
      c.get(issueTokens.repository),
      c.get(historyTokens.history),
      c.get(sharedTokens.transaction),
      c.get(sharedTokens.clock),
    ] as const;
  c.singleton(commentTokens.repository, (c) => new SqliteCommentRepository(c.get(sharedTokens.sql)))
    .singleton(commentTokens.addComment, (c) => new AddComment(...deps(c)))
    .singleton(commentTokens.deleteComment, (c) => new DeleteComment(...deps(c)))
    .singleton(commentTokens.restoreComment, (c) => new RestoreComment(...deps(c)))
    .singleton(commentTokens.purgeComment, (c) => new PurgeComment(...deps(c)));
}
