import type { PathToken } from "../types";

// pointerPath writes a path the way a caller wrote the view:
// ["filters", 0, "field"] is filters[0].field.
export function pointerPath(path: readonly PathToken[]): string {
  let out = "";
  for (const token of path) {
    if (typeof token === "number" && out !== "") {
      out += `[${String(token)}]`;
    } else {
      out += (out === "" ? "" : ".") + String(token);
    }
  }
  return out;
}

// keyPath names the key at fault; an empty key at the top has no path, so the
// view itself is named.
export function keyPath(path: readonly PathToken[]): string {
  const p = pointerPath(path);
  return p === "" ? "view" : p;
}
