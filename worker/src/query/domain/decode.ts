import { isCalendarDate, nextDay, toTimestamp } from "../../shared/domain/time";
import type { Zone } from "../../shared/domain/zone";
import type { Decoded, FieldSpec } from "../types";
import { booleanValues } from "./enum-values";

export type DecodeResult =
  { readonly ok: true; readonly value: Decoded } | { readonly ok: false; readonly message: string };

const instant = /^(\d{4}-\d{2}-\d{2})T(\d{2}):(\d{2}):(\d{2})(\.\d+)?(?:Z|[+-](\d{2}):(\d{2}))$/;

const bad = (message: string): DecodeResult => ({ ok: false, message });
const good = (value: Decoded): DecodeResult => ({ ok: true, value });

// decode reads one filter value as the field's kind, by its JSON type: an id
// is a whole number above 0, an enum, date or text is a string, a bool is true
// or false. A datetime is a date, meaning that whole day in the zone, or an
// RFC 3339 time with an offset. The message says what was wrong, for the
// caller to place.
export function decode(field: FieldSpec, value: unknown, zone: Zone): DecodeResult {
  switch (field.kind) {
    case "id":
      // Below 2^63, as an id the store could ever have given.
      return typeof value === "number" && Number.isInteger(value) && value > 0 && value < 2 ** 63
        ? good(value)
        : bad("must be a positive whole number");
    case "bool":
      return typeof value === "boolean" && booleanValues.includes(value)
        ? good(value)
        : bad("must be true or false");
    case "enum": {
      const members = field.values ?? [];
      return typeof value === "string" && members.includes(value)
        ? good(value)
        : bad(`must be ${orList(members)}`);
    }
    case "text":
      return typeof value === "string" && value.trim() !== ""
        ? good(value.trim())
        : bad("must be a non-empty string");
    case "date":
      return typeof value === "string" && isCalendarDate(value)
        ? good(value)
        : bad("must be a date in YYYY-MM-DD form");
    case "datetime":
      if (typeof value === "string") {
        if (isCalendarDate(value)) {
          return good({
            start: zone.startOfDay(value),
            end: zone.startOfDay(nextDay(value)),
            day: true,
          });
        }
        const m = instant.exec(value);
        if (m !== null && isInstant(m)) {
          // Stored times are whole seconds, so an instant within a second
          // keeps the seconds on either side of it.
          const whole = Math.floor(Date.parse(value) / 1000) * 1000;
          const within = /[1-9]/.test(m[5] ?? "");
          return good({
            start: toTimestamp(new Date(whole)),
            end: toTimestamp(new Date(within ? whole + 1000 : whole)),
            day: false,
          });
        }
      }
      return bad("must be a date in YYYY-MM-DD form or an RFC 3339 time");
  }
}

function isInstant(m: RegExpExecArray): boolean {
  if (!isCalendarDate(m[1] ?? "")) return false;
  const n = (i: number) => Number(m[i] ?? "0");
  return n(2) < 24 && n(3) < 60 && n(4) < 60 && n(6) < 24 && n(7) < 60;
}

export function orList(values: readonly string[]): string {
  if (values.length === 0) return "nothing";
  if (values.length === 1) return values[0] ?? "";
  return `${values.slice(0, -1).join(", ")} or ${values.at(-1) ?? ""}`;
}
