import { InvalidError } from "../domain/invalid-error";

export type Json = Record<string, unknown>;

// These readers check a field's JSON type at an inbound edge, HTTP or RPC;
// what the value may be is the domain's to decide. A wrong type names the
// field, as the domain's errors do: field defaults to the key, and an RPC
// caller's camelCase key is named in the domain's snake_case.

export function object(value: unknown, field = "body", label = "The body"): Json {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    throw new InvalidError(field, `${label} must be a JSON object.`);
  }
  return value as Json;
}

// Refuse typos and unsupported edits instead of silently dropping them.
export function allowedKeys(body: Json, keys: readonly string[]): Json {
  for (const key of Object.keys(body)) {
    if (!keys.includes(key)) throw new InvalidError(key, `${key} is not a supported field.`);
  }
  return body;
}

export function text(body: Json, key: string, field = key): string | undefined {
  const v = body[key];
  if (v === undefined) return undefined;
  if (typeof v !== "string") throw new InvalidError(field, `${field} must be a string.`);
  return v;
}

export function nullableText(body: Json, key: string, field = key): string | null | undefined {
  return body[key] === null ? null : text(body, key, field);
}

export function nullableId(body: Json, key: string, field = key): number | null | undefined {
  const v = body[key];
  if (v === undefined || v === null) return v;
  if (typeof v !== "number") throw new InvalidError(field, `${field} must be a number.`);
  return v;
}

export function textList(body: Json, key: string, field = key): string[] | undefined {
  const v = body[key];
  if (v === undefined) return undefined;
  if (!Array.isArray(v) || !v.every((item) => typeof item === "string")) {
    throw new InvalidError(field, `${field} must be a list of strings.`);
  }
  return v;
}

export function requiredText(body: Json, key: string, field = key): string {
  const v = text(body, key, field);
  if (v === undefined) throw new InvalidError(field, `${field} is required.`);
  return v;
}

export function requiredId(body: Json, key: string, field = key): number {
  const v = nullableId(body, key, field);
  if (v == null) throw new InvalidError(field, `${field} is required.`);
  return v;
}

// requiredString checks a value passed on its own rather than in an object,
// such as an RPC method's comment body or label name.
export function requiredString(value: unknown, field: string): string {
  if (typeof value !== "string") throw new InvalidError(field, `${field} must be a string.`);
  return value;
}

// pick copies the keys that are present, so absent stays absent under
// exactOptionalPropertyTypes and in patches.
export function pick<T extends Record<string, unknown>>(
  values: T,
): { [K in keyof T]?: Exclude<T[K], undefined> } {
  return Object.fromEntries(Object.entries(values).filter(([, v]) => v !== undefined)) as {
    [K in keyof T]?: Exclude<T[K], undefined>;
  };
}
