import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { LinkRepository } from "../../domain/contracts/link-repository";
import { linkRemoved } from "../../domain/link-changes";
import { linkRef } from "../../domain/link-ref";
import type { HomeDir, Link } from "../../types";

export class RemoveLink {
  readonly #links: LinkRepository;
  readonly #issues: IssueRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;
  readonly #home: HomeDir;

  constructor(
    links: LinkRepository,
    issues: IssueRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
    home: HomeDir,
  ) {
    this.#links = links;
    this.#issues = issues;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
    this.#home = home;
  }

  // execute finds the link by a URL, path or typed ref, matched as the issue
  // list's link filter matches.
  execute(issueId: IssueId, input: string, meta: WriteMeta = {}): Link {
    const checked = checkMeta(meta);
    return this.#tx.run(() => {
      const issue = this.#issues.find(issueId);
      if (issue === null) {
        throw new NotFoundError(`Issue ${issueId} does not exist.`);
      }
      const now = this.#clock.now();
      const touched = issue.touch(now);
      const ref = linkRef(input, this.#home);
      const link = this.#links.find(issueId, ref);
      if (link === null) {
        throw new NotFoundError(`Issue ${issueId} has no link to ${ref}.`);
      }
      this.#links.remove(link);
      this.#issues.save(touched);
      this.#history.record("remove_link", now, checked, [linkRemoved(issueId, link)]);
      return link;
    });
  }
}
