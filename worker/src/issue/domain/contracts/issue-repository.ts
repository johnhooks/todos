import type { IssueId, ProjectId, Timestamp } from "../../../shared/types";
import type { IssueData } from "../../types";
import type { Issue } from "../issue";

// IssueRepository is the write side: load an issue, apply its rules, save it.
// Every method is synchronous so a use case can run in one transaction.
export interface IssueRepository {
  // find returns the issue, deleted or not, or null when none has the id.
  find(id: IssueId): Issue | null;
  add(data: IssueData): Issue;
  save(issue: Issue): void;
  // subtree returns root and every issue below it, deleted or not, by id.
  subtree(root: IssueId): IssueId[];
  // markDeleted marks the live issues among ids deleted at, as part of root's
  // delete, and returns them by id.
  markDeleted(ids: readonly IssueId[], at: Timestamp, root: IssueId): IssueId[];
  // markRestored brings back the issues among ids that went with root's
  // delete, and returns them by id; one deleted on its own before stays.
  markRestored(ids: readonly IssueId[], root: IssueId): IssueId[];
  // clearProject takes a purged project off every issue it held, deleted or
  // not, moving their updated time, and returns them by id.
  clearProject(projectId: ProjectId, at: Timestamp): IssueId[];
  // purge removes the issues for good, once what they hold is gone.
  purge(ids: readonly IssueId[]): void;
}
