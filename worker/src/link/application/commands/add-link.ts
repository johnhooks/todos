import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import { ConflictError } from "../../../shared/domain/conflict-error";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { LinkRepository } from "../../domain/contracts/link-repository";
import { linkAdded } from "../../domain/link-changes";
import { linkInput } from "../../domain/link-input";
import type { HomeDir, Link } from "../../types";

export class AddLink {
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

  // execute links the issue, whatever its status, to a URL or path. Another
  // issue may link the same thing; this one may not twice.
  execute(issueId: IssueId, input: string, meta: WriteMeta = {}): Link {
    const checked = checkMeta(meta);
    return this.#tx.run(() => {
      const issue = this.#issues.find(issueId);
      if (issue === null) {
        throw new NotFoundError(`Issue ${issueId} does not exist.`);
      }
      const now = this.#clock.now();
      const touched = issue.touch(now);
      const parsed = linkInput(input, this.#home);
      if (this.#links.find(issueId, parsed.ref) !== null) {
        throw new ConflictError(`Issue ${issueId} already links to ${parsed.ref}.`, "url");
      }
      const link = this.#links.add(issueId, parsed, now);
      this.#issues.save(touched);
      this.#history.record("add_link", now, checked, [linkAdded(issueId, link)]);
      return link;
    });
  }
}
