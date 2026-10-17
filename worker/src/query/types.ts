import type { Timestamp } from "../shared/types";

// A step into a JSON document: an object key or an array index.
export type PathToken = string | number;

// Operator names follow DataViews, so a view passes between layers as is.
export type Operator =
  | "is"
  | "isNot"
  | "isAny"
  | "isNone"
  | "isAll"
  | "before"
  | "after"
  | "beforeInc"
  | "afterInc"
  | "on";

export type Direction = "asc" | "desc";

// A filter as given. Its operator is any string until a list checks it, so an
// unknown one can be named.
export interface Filter {
  readonly field: string;
  readonly operator: string;
  readonly value: unknown;
}

export interface Sort {
  readonly field: string;
  // Absent means ascending.
  readonly direction?: string;
}

// View asks for a list. Page 0 is the first page; perPage 0 is every match.
export interface View {
  readonly search?: string;
  readonly filters?: readonly Filter[];
  readonly sort?: Sort;
  readonly page?: number;
  readonly perPage?: number;
}

// The type of a field's values, judged by their JSON type: a number is never
// text and a string is never an id.
export type FieldKind = "enum" | "id" | "bool" | "date" | "datetime" | "text";

export interface FieldSpec {
  readonly kind: FieldKind;
  // The members of an enum.
  readonly values?: readonly string[];
  readonly ops: readonly Operator[];
  // is and isNot accept null, matching an empty field.
  readonly nullable?: boolean;
}

// ListSpec is everything a list allows, without its SQL.
export interface ListSpec {
  readonly fields: Readonly<Record<string, FieldSpec>>;
  readonly sorts: readonly string[];
  readonly defaultSort: { readonly field: string; readonly direction: Direction };
  readonly searchable: boolean;
  // The filters added for fields the view leaves out.
  defaults(view: View): readonly Filter[];
}

// A datetime value: a whole day in the zone, from start to just before end,
// or an instant, for which start and end are the whole seconds at or before
// and at or after it, equal unless it falls within a second.
export interface Moment {
  readonly start: Timestamp;
  readonly end: Timestamp;
  readonly day: boolean;
}

export type Decoded = string | number | boolean | Moment;

export interface AppliedFilter {
  readonly field: string;
  readonly operator: Operator;
  // One value, several for the list operators, none for null.
  readonly values: readonly Decoded[];
}

// AppliedView is a view checked against a list, its defaults added and its
// values decoded, ready to compile.
export interface AppliedView {
  readonly search: string | null;
  readonly filters: readonly AppliedFilter[];
  readonly sort: { readonly field: string; readonly direction: Direction };
  // 0 for no limit.
  readonly limit: number;
  readonly offset: number;
  // The page lies past every match, so only the total is counted.
  readonly beyond: boolean;
  // The view as applied, to return with the page so it can be passed back.
  readonly view: AppliedViewJson;
}

export interface AppliedViewJson {
  readonly search?: string;
  readonly filters?: readonly Filter[];
  readonly sort: { readonly field: string; readonly direction: Direction };
  readonly page: number;
  readonly perPage?: number;
}

export interface Page<T> {
  readonly items: readonly T[];
  readonly total: number;
  readonly page: number;
  readonly per_page: number;
  readonly total_pages: number;
  readonly view: AppliedViewJson;
}
