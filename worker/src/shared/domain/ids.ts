import type { CommentId, IssueId, ProjectId } from "../types";
import { InvalidError } from "./invalid-error";

function check(field: string, value: number): number {
  if (!Number.isSafeInteger(value) || value < 1) {
    throw new InvalidError(field, "An id must be a whole number above 0.");
  }
  return value;
}

export const issueId = (value: number, field = "id"): IssueId => check(field, value) as IssueId;
export const projectId = (value: number, field = "project_id"): ProjectId =>
  check(field, value) as ProjectId;
export const commentId = (value: number, field = "id"): CommentId =>
  check(field, value) as CommentId;
