import type { HomeDir } from "../types";
import { parseLink } from "./parse-link";

const githubRef = /^([^/#\s]+\/[^/#\s]+)#([0-9]+)$/;
const linearKey = /^[A-Za-z][A-Za-z0-9]*-[0-9]+$/;

// linkRef turns a URL, path or typed ref into the ref it names, so every
// place that finds a link matches the same way. A typed GitHub or Linear ref
// is written as parseLink would write it; anything else matches as given.
export function linkRef(input: string, home: HomeDir): string {
  const parsed = parseLink(input, home);
  if (parsed.ok) return parsed.link.ref;
  const text = input.trim();
  const m = githubRef.exec(text);
  if (m !== null) {
    const n = (m[2] ?? "").replace(/^0+/, "");
    if (n !== "") return `${(m[1] ?? "").toLowerCase()}#${n}`;
  }
  if (linearKey.test(text)) return text.toUpperCase();
  return text;
}
