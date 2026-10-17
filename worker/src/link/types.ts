import type { IssueId, Timestamp } from "../shared/types";

export type LinkKind =
  "github_pr" | "github_issue" | "linear_issue" | "slack_thread" | "file" | "url";

// ParsedLink is a URL or path recognised: its kind, the canonical ref that
// matches the same thing however it was pasted, and the input as given.
export interface ParsedLink {
  readonly kind: LinkKind;
  readonly ref: string;
  readonly url: string;
}

export type ParseResult =
  | { readonly ok: true; readonly link: ParsedLink }
  | { readonly ok: false; readonly reason: "not_a_link" | "no_home" };

// HomeDir is the owner's home directory, for `~/` paths, or null when unset.
export type HomeDir = string | null;

export interface Link {
  readonly id: number;
  readonly issueId: IssueId;
  readonly kind: LinkKind;
  readonly ref: string;
  readonly url: string;
  readonly createdAt: Timestamp;
}

export interface LinkView {
  readonly id: number;
  readonly kind: LinkKind;
  readonly ref: string;
  readonly url: string;
  readonly title: string | null;
  readonly state: string | null;
  readonly detail: string | null;
  readonly checked_at: string | null;
  readonly created_at: string;
}
