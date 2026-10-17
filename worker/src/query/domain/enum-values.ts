import type { FieldSpec } from "../types";

// Boolean enums keep their JSON boolean values, not strings or numbers.
export const booleanValues = [true, false] as const;

export function enumValues(field: FieldSpec): readonly (string | boolean)[] | undefined {
  if (field.kind === "bool") return booleanValues;
  if (field.kind === "enum") return field.values ?? [];
  return undefined;
}
