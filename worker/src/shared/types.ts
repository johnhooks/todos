declare const brand: unique symbol;

export type ErrorCode = "not_found" | "invalid" | "conflict" | "internal";

// Ids are numbers at runtime but distinct types, so passing a project id where
// an issue id belongs does not compile.
type Id<Name extends string> = number & { readonly [brand]: Name };

export type IssueId = Id<"IssueId">;
export type ProjectId = Id<"ProjectId">;
export type LabelId = Id<"LabelId">;
export type CommentId = Id<"CommentId">;

// A UTC time with second precision, `2026-10-14T09:00:00Z`, as every stored
// timestamp is. Strings in this form sort in time order.
export type Timestamp = string & { readonly [brand]: "Timestamp" };

export interface Page<T> {
  readonly items: readonly T[];
  readonly page: number;
  readonly per_page: number;
  readonly total: number;
  readonly total_pages: number;
}

export interface Paging {
  readonly page: number;
  // 0 means every match on one page.
  readonly perPage: number;
}
