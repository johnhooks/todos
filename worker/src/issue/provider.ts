import { historyTokens } from "../history/tokens";
import { projectTokens } from "../project/tokens";
import type { Container } from "../shared/infrastructure/container";
import { sharedTokens } from "../shared/tokens";
import { AddIssue } from "./application/commands/add-issue";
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
    .singleton(issueTokens.getIssue, (c) => new GetIssue(c.get(issueTokens.reader)))
    .singleton(
      issueTokens.listIssues,
      (c) =>
        new ListIssues(
          c.get(issueTokens.reader),
          c.get(sharedTokens.clock),
          c.get(sharedTokens.zone),
        ),
    );
}
