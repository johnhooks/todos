import { InvalidError } from "../../shared/domain/invalid-error";
import type { HomeDir, ParsedLink } from "../types";
import { parseLink } from "./parse-link";

// linkInput parses a link a caller gave, refusing what is not one and naming
// the input, so a write given several links says which one failed.
export function linkInput(input: string, home: HomeDir): ParsedLink {
  const parsed = parseLink(input, home);
  if (parsed.ok) return parsed.link;
  const quoted = JSON.stringify(input.trim());
  if (parsed.reason === "no_home") {
    throw new InvalidError(
      "url",
      `Link ${quoted} is a home path, and HOME is not set; give an absolute path.`,
    );
  }
  throw new InvalidError("url", `Link ${quoted} is not a URL or an absolute path.`);
}
