import { Token } from "../shared/infrastructure/token";
import type { AddIssue } from "./application/commands/add-issue";
import type { DeleteIssue } from "./application/commands/delete-issue";
import type { PurgeIssue } from "./application/commands/purge-issue";
import type { RestoreIssue } from "./application/commands/restore-issue";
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
  deleteIssue: new Token<DeleteIssue>("issue.DeleteIssue"),
  restoreIssue: new Token<RestoreIssue>("issue.RestoreIssue"),
  purgeIssue: new Token<PurgeIssue>("issue.PurgeIssue"),
  getIssue: new Token<GetIssue>("issue.GetIssue"),
  listIssues: new Token<ListIssues>("issue.ListIssues"),
};
