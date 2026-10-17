import { describe, expect, it } from "vitest";
import { cleanPath } from "../../src/link/domain/clean-path";
import { linkInput } from "../../src/link/domain/link-input";
import { linkRef } from "../../src/link/domain/link-ref";
import { parseLink } from "../../src/link/domain/parse-link";
import type { LinkKind, ParsedLink } from "../../src/link/types";
import { InvalidError } from "../../src/shared/domain/invalid-error";

const home = "/home/test";

function parsed(input: string, dir: string | null = home): ParsedLink | null {
  const r = parseLink(input, dir);
  return r.ok ? r.link : null;
}

// The Go app's TestParse cases, with HOME set to /home/test.
describe("parseLink", () => {
  it.each<[string, string, LinkKind, string]>([
    ["pull request", "https://github.com/acme/repo/pull/12", "github_pr", "acme/repo#12"],
    [
      "pull request tab and upper-case owner",
      "https://github.com/Acme/Repo/pull/12/files",
      "github_pr",
      "acme/repo#12",
    ],
    ["github issue", "https://github.com/acme/repo/issues/7", "github_issue", "acme/repo#7"],
    [
      "github issue with comment anchor",
      "https://github.com/acme/repo/issues/7#issuecomment-1",
      "github_issue",
      "acme/repo#7",
    ],
    [
      "github repo page is a plain url",
      "https://github.com/acme/repo",
      "url",
      "https://github.com/acme/repo",
    ],
    ["linear issue", "https://linear.app/acme/issue/ABC-123", "linear_issue", "ABC-123"],
    [
      "linear issue with slug",
      "https://linear.app/acme/issue/ABC-123/fix-the-thing",
      "linear_issue",
      "ABC-123",
    ],
    ["linear key upper-cased", "https://linear.app/acme/issue/abc-9", "linear_issue", "ABC-9"],
    [
      "slack message",
      "https://acme.slack.com/archives/C0123/p1700000000123456",
      "slack_thread",
      "C0123/1700000000.123456",
    ],
    [
      "slack reply uses thread root",
      "https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=1699999999.000100&cid=C0123",
      "slack_thread",
      "C0123/1699999999.000100",
    ],
    ["absolute path", "/home/test/notes/plan.md", "file", "/home/test/notes/plan.md"],
    ["home path", "~/notes/plan.md", "file", "/home/test/notes/plan.md"],
    ["file url", "file:///home/test/notes/plan.md", "file", "/home/test/notes/plan.md"],
    ["path is cleaned", "/home/test/notes/../plan.md", "file", "/home/test/plan.md"],
    [
      "other url drops fragment",
      "https://example.com/doc?x=1#section",
      "url",
      "https://example.com/doc?x=1",
    ],
    ["surrounding space ignored", "  https://example.com/a  ", "url", "https://example.com/a"],
    ["leading zeros dropped", "https://github.com/acme/repo/pull/012", "github_pr", "acme/repo#12"],
    [
      "github url without a repo",
      "https://github.com/acme//pull/1",
      "url",
      "https://github.com/acme//pull/1",
    ],
    [
      "github number zero",
      "https://github.com/acme/repo/pull/00",
      "url",
      "https://github.com/acme/repo/pull/00",
    ],
    [
      "slack url without a channel",
      "https://acme.slack.com/archives//p1700000000123456",
      "url",
      "https://acme.slack.com/archives//p1700000000123456",
    ],
    [
      "thread timestamp that is not one",
      "https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=soon",
      "slack_thread",
      "C0123/1700000000.123456",
    ],
    // Beyond Go's cases: what the port reads itself rather than through URL.
    [
      "scheme lowercased, host and path kept",
      "HTTPS://Example.com/A%2fb c?Q#f",
      "url",
      "https://Example.com/A%2fb c?Q",
    ],
    ["url without a path keeps no slash", "https://example.com", "url", "https://example.com"],
    ["port read past", "https://github.com:443/acme/repo/pull/3", "github_pr", "acme/repo#3"],
    [
      "user info read past",
      "https://me@github.com/acme/repo/issues/4",
      "github_issue",
      "acme/repo#4",
    ],
    ["ipv6 host", "http://[::1]:8080/x", "url", "http://[::1]:8080/x"],
    ["file url with a host", "file://laptop/home/test/a.md", "file", "/home/test/a.md"],
    ["file url without slashes", "file:/home/test/a.md?x#y", "file", "/home/test/a.md"],
    [
      "escaped path segment read decoded",
      "https://github.com/acme/repo/%70ull/5",
      "github_pr",
      "acme/repo#5",
    ],
  ])("reads a %s", (_name, input, kind, ref) => {
    expect(parsed(input)).toEqual({ kind, ref, url: input.trim() });
  });

  it.each([
    ["line break", "/home/test/a\nb.md"],
    ["other control character", "https://example.com/a\u0000b"],
    ["escaped line break", "file:///home/test/a%0Ab.md"],
    ["path ending in a space", "/ /"],
    ["url ref ending in a space", "http://00? #"],
    ["plain text", "see the thing"],
    ["empty input", "   "],
    ["relative path", "notes/plan.md"],
    ["other scheme", "ftp://example.com/x"],
    ["url without host", "https:///x"],
    // Beyond Go's cases: authorities and escapes Go's net/url refuses.
    ["url with user info but no host", "https://me@/x"],
    ["space in the host", "http://a b/x"],
    ["port that is not a number", "http://example.com:http/x"],
    ["unclosed ipv6 host", "http://[::1/x"],
    ["escaped ascii in the host", "https://%67ithub.com/acme/repo/pull/1"],
    ["bad user info", "https://a{b@example.com/"],
    ["bad escape in the path", "https://example.com/%zz"],
    ["opaque http url", "http:example.com"],
    ["opaque file url", "file:home/test/a.md"],
    ["file url with a bad host", "file://a b/home/test/a.md"],
    ["missing scheme", ":foo"],
  ])("refuses a %s", (_name, input) => {
    expect(parseLink(input, home)).toEqual({ ok: false, reason: "not_a_link" });
  });

  it("reads a home path under HOME, made absolute and clean", () => {
    expect(parsed("~/notes/../plans/q4.md", "/Users/sam")).toEqual({
      kind: "file",
      ref: "/Users/sam/plans/q4.md",
      url: "~/notes/../plans/q4.md",
    });
    expect(parsed("~/a", "/Users/sam/")?.ref).toBe("/Users/sam/a");
  });

  it("refuses a home path with no HOME, and takes absolute paths without one", () => {
    expect(parseLink("~/notes/q4.md", null)).toEqual({ ok: false, reason: "no_home" });
    expect(parsed("/Users/sam/notes/q4.md", null)?.ref).toBe("/Users/sam/notes/q4.md");
    expect(parsed("file:///Users/sam/notes/q4.md", null)?.ref).toBe("/Users/sam/notes/q4.md");
  });
});

describe("linkInput", () => {
  it("names the input when refusing it", () => {
    expect(() => linkInput(" see the thing ", home)).toThrow(
      new InvalidError("url", 'Link "see the thing" is not a URL or an absolute path.'),
    );
  });

  it("says to give an absolute path when HOME is not set", () => {
    try {
      linkInput("~/notes/q4.md", null);
      expect.fail("expected an InvalidError");
    } catch (err) {
      expect(err).toBeInstanceOf(InvalidError);
      expect(err).toMatchObject({
        field: "url",
        message: expect.stringMatching(/"~\/notes\/q4\.md".*absolute path/) as unknown,
      });
    }
  });

  it("quotes a control character rather than passing it on raw", () => {
    expect(() => linkInput("a\u0007b", home)).toThrow(/"a\\u0007b"/);
  });
});

// The Go app's TestRef cases.
describe("linkRef", () => {
  it.each([
    ["pull request url", "https://github.com/Acme/Repo/pull/12/files", "acme/repo#12"],
    ["linear url", "https://linear.app/acme/issue/abc-123/slug", "ABC-123"],
    ["home path", "~/notes/plan.md", "/home/test/notes/plan.md"],
    ["typed github ref", "acme/repo#12", "acme/repo#12"],
    ["typed github ref in another case", "ACME/Repo#12", "acme/repo#12"],
    ["typed github ref with leading zeros", "acme/repo#012", "acme/repo#12"],
    ["typed github ref of zero stays as given", "acme/repo#0", "acme/repo#0"],
    ["typed linear key", "ABC-123", "ABC-123"],
    ["typed linear key in lower case", " abc-123 ", "ABC-123"],
    ["slack ref", "C0123/1700000000.123456", "C0123/1700000000.123456"],
    ["plain string", "  see the thing ", "see the thing"],
  ])("reads a %s", (_name, input, want) => {
    expect(linkRef(input, home)).toBe(want);
  });

  it("matches a home path as given when HOME is not set", () => {
    expect(linkRef("~/notes/plan.md", null)).toBe("~/notes/plan.md");
  });
});

describe("cleanPath", () => {
  it.each([
    ["/", "/"],
    ["//a//b/", "/a/b"],
    ["/a/./b/../c", "/a/c"],
    ["/../a", "/a"],
    ["/a/b/../../..", "/"],
    ["a/../..", ".."],
    ["a/..", "."],
    ["", "."],
  ])("cleans %j to %j", (path, want) => {
    expect(cleanPath(path)).toBe(want);
  });
});

// The guarantees the Go app's FuzzParse checks, over its seeds, its saved
// failures, and inputs made from them by inserting characters that mattered
// before: separators, escapes, spaces and controls.
describe("parseLink properties", () => {
  const seeds = [
    "https://github.com/acme/repo/pull/12",
    "https://github.com/Acme/Repo/pull/12/files",
    "https://github.com/acme/repo/issues/7#issuecomment-1",
    "https://linear.app/acme/issue/ABC-123/fix-the-thing",
    "https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=1699999999.000100",
    "/home/test/notes/plan.md",
    "~/notes/plan.md",
    "file:///home/test/notes/plan.md",
    "https://example.com/doc?x=1#section",
    "http://[::1]/x",
    "https://github.com/acme/repo/pull/012",
    "https://github.com/acme//pull/1",
    "https://github.com/acme/repo/pull/0",
    "https://acme.slack.com/archives//p1700000000123456",
    "https://acme.slack.com/archives/C0123/p1700000000123456?thread_ts=soon",
    "file:///home/test/a%0Ab.md",
    "/home/test/notes/plan.md ",
    "https://example.com/a? #b",
    "/ /",
    "http://00? #",
  ];
  const pieces = [
    "/",
    "//",
    "#",
    "?",
    "%",
    "%20",
    "%0A",
    "%2F",
    " ",
    "\t",
    ":",
    "@",
    "[",
    "]",
    ".",
    "..",
    "0",
    "~",
    "A",
    "é",
  ];

  // A fixed seed, so a failure reproduces.
  let state = 7;
  const next = (n: number) => {
    state = (state * 1103515245 + 12345) % 2147483648;
    return state % n;
  };
  const inputs = [...seeds];
  for (const seed of seeds) {
    for (let i = 0; i < 100; i++) {
      const at = next(seed.length + 1);
      inputs.push(seed.slice(0, at) + (pieces[next(pieces.length)] ?? "") + seed.slice(at));
    }
  }

  const control = /\p{Cc}/u;
  const kinds: LinkKind[] = [
    "github_pr",
    "github_issue",
    "linear_issue",
    "slack_thread",
    "file",
    "url",
  ];

  it("holds for every input that parses", () => {
    let links = 0;
    for (const input of inputs) {
      const l = parsed(input);
      if (l === null) continue;
      links++;
      expect(kinds, input).toContain(l.kind);
      expect(l.ref.trim(), input).not.toBe("");
      expect(control.test(l.ref) || l.ref !== l.ref.trim(), input).toBe(false);
      expect(l.url, input).toBe(input.trim());
      expect(parsed(l.url), input).toEqual(l);
      if (l.kind === "github_pr" || l.kind === "github_issue") {
        expect(l.ref, input).toMatch(/^[^/#A-Z]+\/[^/#A-Z]+#[1-9][0-9]*$/);
      } else if (l.kind === "slack_thread") {
        expect(l.ref, input).toMatch(/^[^/]+\//);
      } else if (l.kind === "url" || l.kind === "file") {
        // A ref that is itself a URL or path names the same thing, so a list
        // filter given the ref finds the link.
        expect(parsed(l.ref), input).toMatchObject({ kind: l.kind, ref: l.ref });
      }
    }
    expect(links).toBeGreaterThan(inputs.length / 3);
  });
});
