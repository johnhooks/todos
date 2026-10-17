import { commentTokens } from "../comment/tokens";
import { historyTokens } from "../history/tokens";
import { labelTokens } from "../label/tokens";
import { linkTokens } from "../link/tokens";
import { projectTokens } from "../project/tokens";
import { relationTokens } from "../relation/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddIssue } from "./application/commands/add-issue";
import { DeleteIssue } from "./application/commands/delete-issue";
import { PurgeIssue } from "./application/commands/purge-issue";
import { RestoreIssue } from "./application/commands/restore-issue";
import { UpdateIssue } from "./application/commands/update-issue";
import { GetIssue } from "./application/queries/get-issue";
import { ListIssues } from "./application/queries/list-issues";
import { SqliteIssueReader } from "./infrastructure/sqlite-issue-reader";
import { SqliteIssueRepository } from "./infrastructure/sqlite-issue-repository";
import { issueTokens } from "./tokens";

export function registerIssues(c: Container): void {
  c.singleton(issueTokens.repository, (c) => new SqliteIssueRepository(c.get(sharedTokens.sql)))
    .singleton(issueTokens.reader, (c) => new SqliteIssueReader(c.get(sharedTokens.sql)))
    .singleton(
      issueTokens.addIssue,
      (c) =>
        new AddIssue(
          c.get(issueTokens.repository),
          c.get(projectTokens.repository),
          c.get(historyTokens.history),
          c.get(sharedTokens.transaction),
          c.get(sharedTokens.clock),
          c.get(linkTokens.repository),
          c.get(linkTokens.home),
        ),
    )
    .singleton(
      issueTokens.updateIssue,
      (c) =>
        new UpdateIssue(
          c.get(issueTokens.repository),
          c.get(projectTokens.repository),
          c.get(historyTokens.history),
          c.get(sharedTokens.transaction),
          c.get(sharedTokens.clock),
        ),
    )
    .singleton(
      issueTokens.deleteIssue,
      (c) =>
        new DeleteIssue(
          c.get(issueTokens.repository),
          c.get(historyTokens.history),
          c.get(sharedTokens.transaction),
          c.get(sharedTokens.clock),
        ),
    )
    .singleton(
      issueTokens.restoreIssue,
      (c) =>
        new RestoreIssue(
          c.get(issueTokens.repository),
          c.get(historyTokens.history),
          c.get(sharedTokens.transaction),
          c.get(sharedTokens.clock),
        ),
    )
    .singleton(
      issueTokens.purgeIssue,
      (c) =>
        new PurgeIssue(
          c.get(issueTokens.repository),
          c.get(commentTokens.repository),
          c.get(linkTokens.repository),
          c.get(labelTokens.repository),
          c.get(relationTokens.repository),
          c.get(historyTokens.history),
          c.get(sharedTokens.transaction),
        ),
    )
    .singleton(issueTokens.getIssue, (c) => new GetIssue(c.get(issueTokens.reader)))
    .singleton(
      issueTokens.listIssues,
      (c) =>
        new ListIssues(
          c.get(issueTokens.reader),
          c.get(sharedTokens.clock),
          c.get(sharedTokens.zone),
          c.get(linkTokens.home),
        ),
    );
}
