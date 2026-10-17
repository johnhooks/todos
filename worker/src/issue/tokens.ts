import { Token } from "../shared/infrastructure/token";
import type { AddIssue } from "./application/commands/add-issue";
import type { UpdateIssue } from "./application/commands/update-issue";
import type { GetIssue } from "./application/queries/get-issue";
import type { ListIssues } from "./application/queries/list-issues";
import type { IssueReader } from "./domain/contracts/issue-reader";
import type { IssueRepository } from "./domain/contracts/issue-repository";

export const issueTokens = {
  repository: new Token<IssueRepository>("issue.IssueRepository"),
  reader: new Token<IssueReader>("issue.IssueReader"),
  addIssue: new Token<AddIssue>("issue.AddIssue"),
  updateIssue: new Token<UpdateIssue>("issue.UpdateIssue"),
  getIssue: new Token<GetIssue>("issue.GetIssue"),
  listIssues: new Token<ListIssues>("issue.ListIssues"),
};
