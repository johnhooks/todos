import type { LinkRepository } from "../../src/link/domain/contracts/link-repository";
import type { Link, ParsedLink } from "../../src/link/types";
import type { IssueId, Timestamp } from "../../src/shared/types";

export class InMemoryLinkRepository implements LinkRepository {
  readonly links: Link[] = [];
  #next = 1;

  find(issueId: IssueId, ref: string): Link | null {
    return this.links.find((l) => l.issueId === issueId && l.ref === ref) ?? null;
  }

  add(issueId: IssueId, link: ParsedLink, at: Timestamp): Link {
    const added = { id: this.#next++, issueId, ...link, createdAt: at };
    this.links.push(added);
    return added;
  }

  remove(link: Link): void {
    this.links.splice(this.links.indexOf(link), 1);
  }

  purgeIssues(issueIds: readonly IssueId[]): void {
    this.links.splice(
      0,
      this.links.length,
      ...this.links.filter((l) => !issueIds.includes(l.issueId)),
    );
  }
}
