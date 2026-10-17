import { InvalidError } from "../shared/domain/invalid-error";

export type Json = Record<string, unknown>;

// These readers check a field's JSON type at the edge; what the value may be
// is the domain's to decide. A wrong type names the field, as the domain's
// errors do.

export function object(value: unknown): Json {
  if (typeof value !== "object" || value === null || Array.isArray(value)) {
    throw new InvalidError("body", "The body must be a JSON object.");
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

export function text(body: Json, key: string): string | undefined {
  const v = body[key];
  if (v === undefined) return undefined;
  if (typeof v !== "string") throw new InvalidError(key, `${key} must be a string.`);
  return v;
}

export function nullableText(body: Json, key: string): string | null | undefined {
  return body[key] === null ? null : text(body, key);
}

export function nullableId(body: Json, key: string): number | null | undefined {
  const v = body[key];
  if (v === undefined || v === null) return v;
  if (typeof v !== "number") throw new InvalidError(key, `${key} must be a number.`);
  return v;
}

export function requiredText(body: Json, key: string): string {
  const v = text(body, key);
  if (v === undefined) throw new InvalidError(key, `${key} is required.`);
  return v;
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

export function whole(value: string | undefined, key: string): number | undefined {
  if (value === undefined || value === "") return undefined;
  const n = Number(value);
  if (!Number.isSafeInteger(n)) throw new InvalidError(key, `${key} must be a whole number.`);
  return n;
}

export function list(value: string | undefined): string[] | undefined {
  return value === undefined || value === "" ? undefined : value.split(",");
}
