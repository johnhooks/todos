import { InvalidError } from "./invalid-error";

// A control character can drive a terminal or split a column; a line or
// paragraph separator breaks a one-line value; a bidirectional embedding,
// override or isolate can make text read differently from what it holds.
const badCharacter = /[\p{Cc}\u2028\u2029\u202A-\u202E\u2066-\u2069]/u;
const lineBreak = /[\r\n\u2028\u2029]/;
const visible = /[^\s\p{Cf}]/u;

function check(
  field: string,
  label: string,
  value: string,
  multi: boolean,
  required: boolean,
): void {
  // A lone surrogate is the UTF-16 form of invalid UTF-8.
  if (!value.isWellFormed()) {
    throw new InvalidError(field, `${label} must be valid UTF-8.`);
  }
  if (required && blank(value)) {
    throw new InvalidError(field, `${label} is required.`);
  }
  if (!multi && lineBreak.test(value)) {
    throw new InvalidError(field, `${label} must be one line.`);
  }
  const rest = multi ? value.replace(/[\n\t]/g, "") : value;
  if (badCharacter.test(rest)) {
    throw new InvalidError(field, `${label} cannot hold control or text direction characters.`);
  }
}

// blank reports that value shows nothing: only whitespace and formatting
// characters such as a zero-width space or a byte order mark.
export function blank(value: string): boolean {
  return !visible.test(value);
}

// singleLine is a title, a name or a person: trimmed, one line.
export function singleLine(field: string, label: string, value: string, required: boolean): string {
  const trimmed = value.trim();
  check(field, label, trimmed, false, required);
  return trimmed;
}

// multiLine is notes, a description or a comment: line breaks and tabs kept,
// \r\n stored as \n, not trimmed.
export function multiLine(field: string, label: string, value: string, required: boolean): string {
  const normalized = value.replaceAll("\r\n", "\n");
  check(field, label, normalized, true, required);
  return normalized;
}

// optionalLine treats an empty value as none, so clearing a field stores null.
export function optionalLine(field: string, label: string, value: string | null): string | null {
  if (value === null) {
    return null;
  }
  const line = singleLine(field, label, value, false);
  return line === "" ? null : line;
}
