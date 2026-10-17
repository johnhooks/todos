import type { Change } from "../../history/types";
import type { IssueId } from "../../shared/types";
import type { ParsedLink } from "../types";

// A link added on its own and one added with a new issue record the same
// change.
export function linkAdded(issueId: IssueId, link: ParsedLink): Change {
  return { kind: "link_added", issueId, fields: { ref: [null, link.ref], url: [null, link.url] } };
}

export function linkRemoved(issueId: IssueId, link: ParsedLink): Change {
  return {
    kind: "link_removed",
    issueId,
    fields: { ref: [link.ref, null], url: [link.url, null] },
  };
}
