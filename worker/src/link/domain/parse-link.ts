import type { HomeDir, LinkKind, ParseResult } from "../types";
import { cleanPath } from "./clean-path";

// Ported from the Go app's internal/links, so a pasted URL gets the same kind
// and ref in both.

const control = /\p{Cc}/u;
const scheme = /^([A-Za-z][A-Za-z0-9+.-]*):([\s\S]*)$/;
const linearKey = /^[A-Za-z][A-Za-z0-9]*-[0-9]+$/;
const slackPermalink = /^p([0-9]{7,})$/;
const slackTs = /^[0-9]+\.[0-9]{6}$/;

const notALink: ParseResult = { ok: false, reason: "not_a_link" };
const found = (kind: LinkKind, ref: string, url: string): ParseResult => ({
  ok: true,
  link: { kind, ref, url },
});

// parseLink recognises a URL or path. It never touches the network.
export function parseLink(input: string, home: HomeDir): ParseResult {
  const text = input.trim();
  if (text === "" || control.test(text)) return notALink;
  const result = recognise(text, home);
  // The ref is a matching key, so it must survive being typed back in. A
  // decoded escape can put a control character or an edge space in it, and
  // trimming would change which path or URL it names.
  if (result.ok && (control.test(result.link.ref) || result.link.ref !== result.link.ref.trim())) {
    return notALink;
  }
  return result;
}

function recognise(text: string, home: HomeDir): ParseResult {
  if (text.startsWith("/")) return found("file", cleanPath(text), text);
  if (text.startsWith("~/")) {
    if (home === null) return { ok: false, reason: "no_home" };
    return found("file", cleanPath(`${home}/${text.slice(2)}`), text);
  }

  const m = scheme.exec(text);
  if (m === null) return notALink;
  const name = (m[1] ?? "").toLowerCase();
  const rest = m[2] ?? "";
  if (name === "file") return fileUrl(rest, text);
  if (name !== "http" && name !== "https") return notALink;

  // The parts are cut from the text, as Go's net/url does, rather than read
  // with URL, which takes https:///x as host x and resolves `..` segments.
  if (!rest.startsWith("//")) return notALink;
  const afterSlashes = rest.slice(2);
  const authorityEnd = firstOf(afterSlashes, "/?#");
  const host = hostname(afterSlashes.slice(0, authorityEnd))?.toLowerCase();
  if (host === undefined || host === "") return notALink;
  const { path: rawPath, query } = splitTail(afterSlashes.slice(authorityEnd));
  const path = decode(rawPath);
  if (path === null) return notALink;

  const parts = path.replace(/^\/+|\/+$/g, "").split("/");
  const [p0 = "", p1 = "", p2 = "", p3 = ""] = parts;

  if (host === "github.com" || host === "www.github.com") {
    const n = p3.replace(/^0+/, "");
    if (parts.length >= 4 && p0 !== "" && p1 !== "" && /^[0-9]+$/.test(p3) && n !== "") {
      const ref = `${`${p0}/${p1}`.toLowerCase()}#${n}`;
      if (p2 === "pull") return found("github_pr", ref, text);
      if (p2 === "issues") return found("github_issue", ref, text);
    }
  } else if (host === "linear.app") {
    if (parts.length >= 3 && p1 === "issue" && linearKey.test(p2)) {
      return found("linear_issue", p2.toUpperCase(), text);
    }
  } else if (host.endsWith(".slack.com")) {
    const permalink = slackPermalink.exec(p2);
    if (parts.length >= 3 && p0 === "archives" && p1 !== "" && permalink !== null) {
      const digits = permalink[1] ?? "";
      let ts = `${digits.slice(0, -6)}.${digits.slice(-6)}`;
      // A reply's permalink names the reply; the thread is its root.
      const root = new URLSearchParams(query).get("thread_ts");
      if (root !== null && slackTs.test(root)) ts = root;
      return found("slack_thread", `${p1}/${ts}`, text);
    }
  }

  // A plain URL's ref is the text without its fragment, its scheme lowercased
  // as Go writes it. URL.href would also lowercase the host, add a trailing
  // slash and re-encode characters that Go keeps.
  const hash = rest.indexOf("#");
  return found("url", `${name}:${hash < 0 ? rest : rest.slice(0, hash)}`, text);
}

function fileUrl(rest: string, text: string): ParseResult {
  let tail = rest;
  if (tail.startsWith("//")) {
    const after = tail.slice(2);
    const end = firstOf(after, "/?#");
    if (hostname(after.slice(0, end)) === undefined) return notALink;
    tail = after.slice(end);
  }
  const path = decode(splitTail(tail).path);
  if (path === null || !path.startsWith("/")) return notALink;
  return found("file", cleanPath(path), text);
}

function firstOf(s: string, chars: string): number {
  for (let i = 0; i < s.length; i++) {
    if (chars.includes(s.charAt(i))) return i;
  }
  return s.length;
}

function splitTail(tail: string): { path: string; query: string } {
  const hash = tail.indexOf("#");
  const beforeHash = hash < 0 ? tail : tail.slice(0, hash);
  const q = beforeHash.indexOf("?");
  return q < 0
    ? { path: beforeHash, query: "" }
    : { path: beforeHash.slice(0, q), query: beforeHash.slice(q + 1) };
}

// decode percent-decodes a path; a bad escape is not a link, as Go refuses it.
function decode(path: string): string | null {
  try {
    return decodeURIComponent(path);
  } catch {
    return null;
  }
}

// Go refuses an authority whose user info, host or port holds a character
// it does not allow. A host may escape only non-ASCII bytes and `%`, so an
// escaped host can never spell one of the hosts recognised above.
const userinfoChars = /^(?:[A-Za-z0-9\-._:~!$&'()*+,;=@]|%[0-9A-Fa-f]{2})*$/;
const hostChars =
  /^(?:[A-Za-z0-9\-._~!$&'()*+,;=:[\]<>"\u0080-\uffff]|%(?:[89A-Fa-f][0-9A-Fa-f]|25))*$/;
const port = /^(?::[0-9]*)?$/;

// hostname reads the host from an authority as Go's URL.Hostname does, or
// undefined when Go would refuse the authority.
function hostname(authority: string): string | undefined {
  const at = authority.lastIndexOf("@");
  if (at >= 0 && !userinfoChars.test(authority.slice(0, at))) return undefined;
  const host = authority.slice(at + 1);
  if (!hostChars.test(host)) return undefined;
  if (host.startsWith("[")) {
    const end = host.lastIndexOf("]");
    if (end < 0 || !port.test(host.slice(end + 1))) return undefined;
    return host.slice(1, end);
  }
  const colon = host.lastIndexOf(":");
  if (colon < 0) return host;
  return port.test(host.slice(colon)) ? host.slice(0, colon) : undefined;
}
