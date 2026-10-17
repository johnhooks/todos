import type { PathToken } from "../types";
import { JsonError } from "./json-error";

// onKey sees each object key in document order, with the path of the object
// holding it, before its value is read; it may throw to refuse the key.
export type KeyVisitor = (objectPath: readonly PathToken[], key: string) => void;

// Deeper documents are refused rather than risk the stack; no view comes close.
const maxDepth = 1000;

const number = /-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?/y;
const escapes: Record<string, string> = {
  '"': '"',
  "\\": "\\",
  "/": "/",
  b: "\b",
  f: "\f",
  n: "\n",
  r: "\r",
  t: "\t",
};

// readJson builds the value JSON.parse would, but refuses a key repeated in
// an object, which JSON.parse silently resolves to the last, and says where a
// document went wrong.
export function readJson(text: string, onKey?: KeyVisitor): unknown {
  let i = 0;

  const fail = (message: string, at = i): never => {
    throw new JsonError("syntax", message, [], new TextEncoder().encode(text.slice(0, at)).length);
  };

  const space = (): void => {
    while (
      i < text.length &&
      (text[i] === " " || text[i] === "\t" || text[i] === "\n" || text[i] === "\r")
    )
      i++;
  };

  const literal = (word: string, value: unknown): unknown => {
    if (!text.startsWith(word, i)) fail("unexpected character");
    i += word.length;
    return value;
  };

  const string = (): string => {
    i++; // the opening quote
    let out = "";
    let start = i;
    for (;;) {
      if (i >= text.length) fail("unterminated string");
      const code = text.charCodeAt(i);
      if (code === 0x22) {
        out += text.slice(start, i);
        i++;
        return out;
      }
      if (code < 0x20) fail("control character in a string");
      if (code !== 0x5c) {
        i++;
        continue;
      }
      out += text.slice(start, i);
      const e = text[i + 1] ?? "";
      if (e === "u") {
        const hex = text.slice(i + 2, i + 6);
        if (!/^[0-9a-fA-F]{4}$/.test(hex)) fail("bad \\u escape", i);
        out += String.fromCharCode(parseInt(hex, 16));
        i += 6;
      } else {
        const ch = escapes[e];
        if (ch === undefined) return fail("bad escape", i);
        out += ch;
        i += 2;
      }
      start = i;
    }
  };

  const value = (path: readonly PathToken[], depth: number): unknown => {
    if (depth > maxDepth) fail("nested too deeply");
    space();
    const ch = text[i];
    if (ch === "{") return object(path, depth);
    if (ch === "[") return array(path, depth);
    if (ch === '"') return string();
    if (ch === "t") return literal("true", true);
    if (ch === "f") return literal("false", false);
    if (ch === "n") return literal("null", null);
    number.lastIndex = i;
    const m = number.exec(text);
    if (m === null) return fail(i >= text.length ? "unexpected end" : "unexpected character");
    i += m[0].length;
    return Number(m[0]);
  };

  const object = (path: readonly PathToken[], depth: number): Record<string, unknown> => {
    i++;
    const out: Record<string, unknown> = {};
    const seen = new Set<string>();
    space();
    if (text[i] === "}") {
      i++;
      return out;
    }
    for (;;) {
      space();
      if (text[i] !== '"') fail("expected a key");
      const keyAt = i;
      const key = string();
      onKey?.(path, key);
      if (seen.has(key)) {
        throw new JsonError(
          "duplicate",
          `${JSON.stringify(key)} is given twice`,
          [...path, key],
          new TextEncoder().encode(text.slice(0, keyAt)).length,
        );
      }
      seen.add(key);
      space();
      if (text[i] !== ":") fail("expected a colon");
      i++;
      // defineProperty, so a key such as __proto__ is an own property, as
      // JSON.parse makes it.
      Object.defineProperty(out, key, {
        value: value([...path, key], depth + 1),
        enumerable: true,
        writable: true,
        configurable: true,
      });
      space();
      if (text[i] === ",") {
        i++;
        continue;
      }
      if (text[i] === "}") {
        i++;
        return out;
      }
      fail("expected a comma or a closing brace");
    }
  };

  const array = (path: readonly PathToken[], depth: number): unknown[] => {
    i++;
    const out: unknown[] = [];
    space();
    if (text[i] === "]") {
      i++;
      return out;
    }
    for (;;) {
      out.push(value([...path, out.length], depth + 1));
      space();
      if (text[i] === ",") {
        i++;
        continue;
      }
      if (text[i] === "]") {
        i++;
        return out;
      }
      fail("expected a comma or a closing bracket");
    }
  };

  const result = value([], 0);
  space();
  if (i < text.length) fail("more than one value");
  return result;
}
