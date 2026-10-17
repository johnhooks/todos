import type { IssuePatch, NewIssue } from "../issue/types";
import type { NewProject, ProjectPatch } from "../project/types";
import type { ErrorCode } from "../shared/types";

export type { WriteMeta } from "../history/types";

// The object's RPC inputs are the domain's inputs with ids as plain numbers,
// since branded types mean nothing on the wire. The object checks them on
// arrival.
type Wire<T> = { [K in keyof T]: K extends "parentId" | "projectId" ? number | null : T[K] };

export type NewIssueRequest = Wire<NewIssue>;
export type IssuePatchRequest = Wire<IssuePatch>;
export type NewProjectRequest = NewProject;
export type ProjectPatchRequest = ProjectPatch;

export interface ErrorBody {
  readonly code: ErrorCode;
  readonly message: string;
  readonly field?: string;
}

// Outcome is what every RPC method returns. Errors cross the RPC boundary as
// data rather than as thrown classes, which arrive without their prototype
// or fields.
export type Outcome<T> =
  { readonly ok: true; readonly value: T } | { readonly ok: false; readonly error: ErrorBody };
