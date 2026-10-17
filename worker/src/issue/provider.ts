import { historyTokens } from "../history/provider";
import { projectTokens } from "../project/provider";
import type { Container } from "../shared/infrastructure/container";
import { Token } from "../shared/infrastructure/token";
import { sharedTokens } from "../shared/provider";
import { AddIssue } from "./application/commands/add-issue";
import { UpdateIssue } from "./application/commands/update-issue";
import { GetIssue } from "./application/queries/get-issue";
import { ListIssues } from "./application/queries/list-issues";
import type { IssueReader } from "./domain/contracts/issue-reader";
import type { IssueRepository } from "./domain/contracts/issue-repository";
import { SqliteIssueReader } from "./infrastructure/sqlite-issue-reader";
import { SqliteIssueRepository } from "./infrastructure/sqlite-issue-repository";

export const issueTokens = {
  repository: new Token<IssueRepository>("issue.IssueRepository"),
  reader: new Token<IssueReader>("issue.IssueReader"),
  addIssue: new Token<AddIssue>("issue.AddIssue"),
  updateIssue: new Token<UpdateIssue>("issue.UpdateIssue"),
  getIssue: new Token<GetIssue>("issue.GetIssue"),
  listIssues: new Token<ListIssues>("issue.ListIssues"),
};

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
      (c) => new ListIssues(c.get(issueTokens.reader), c.get(sharedTokens.clock)),
    );
}
