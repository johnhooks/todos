import type { CommentRepository } from "../../../comment/domain/contracts/comment-repository";
import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { LabelRepository } from "../../../label/domain/contracts/label-repository";
import type { LinkRepository } from "../../../link/domain/contracts/link-repository";
import type { RelationRepository } from "../../../relation/domain/contracts/relation-repository";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { IssueId } from "../../../shared/types";
import type { IssueRepository } from "../../domain/contracts/issue-repository";

export class PurgeIssue {
  readonly #issues: IssueRepository;
  readonly #comments: CommentRepository;
  readonly #links: LinkRepository;
  readonly #labels: LabelRepository;
  readonly #relations: RelationRepository;
  readonly #history: History;
  readonly #tx: Transaction;

  constructor(
    issues: IssueRepository,
    comments: CommentRepository,
    links: LinkRepository,
    labels: LabelRepository,
    relations: RelationRepository,
    history: History,
    tx: Transaction,
  ) {
    this.#issues = issues;
    this.#comments = comments;
    this.#links = links;
    this.#labels = labels;
    this.#relations = relations;
    this.#history = history;
    this.#tx = tx;
  }

  // execute removes a deleted issue and everything below it for good, with
  // their comments, links, labels and relations at either end, and erases
  // their history. It records nothing: that change would name an issue the
  // purge erases.
  // meta is checked so a bad reason is refused as on any write, though a
  // purge records nothing.
  execute(id: IssueId, meta: WriteMeta = {}): void {
    checkMeta(meta);
    this.#tx.run(() => {
      const issue = this.#issues.find(id);
      if (issue === null) {
        throw new NotFoundError(`Issue ${id} does not exist.`);
      }
      issue.assertDeleted();
      const tree = this.#issues.subtree(id);
      this.#comments.purgeIssues(tree);
      this.#links.purgeIssues(tree);
      this.#labels.purgeIssues(tree);
      this.#relations.purgeIssues(tree);
      this.#history.erase({ issues: tree });
      this.#issues.purge(tree);
      this.#history.pruneEmpty();
    });
  }
}
