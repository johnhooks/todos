import type { IssueId, ProjectId, Timestamp } from "../../shared/types";
import { priorityFromNumber } from "../domain/priority";
import type { IssueState, IssueStatus } from "../types";

export interface IssueRow extends Record<string, SqlStorageValue> {
  id: number;
  parent_id: number | null;
  project_id: number | null;
  title: string;
  notes: string;
  status: string;
  priority: number;
  waiting_on: string | null;
  owed_to: string | null;
  due_on: string | null;
  snoozed_until: string | null;
  source: string;
  created_at: string;
  updated_at: string;
  closed_at: string | null;
  deleted_at: string | null;
}

// Stored rows were checked when written, so they are converted, not validated.
export function issueState(r: IssueRow): IssueState {
  return {
    id: r.id as IssueId,
    parentId: r.parent_id as IssueId | null,
    projectId: r.project_id as ProjectId | null,
    title: r.title,
    notes: r.notes,
    status: r.status as IssueStatus,
    priority: priorityFromNumber(r.priority),
    waitingOn: r.waiting_on,
    owedTo: r.owed_to,
    dueOn: r.due_on,
    snoozedUntil: r.snoozed_until,
    source: r.source,
    createdAt: r.created_at as Timestamp,
    updatedAt: r.updated_at as Timestamp,
    closedAt: r.closed_at as Timestamp | null,
    deletedAt: r.deleted_at as Timestamp | null,
  };
}
