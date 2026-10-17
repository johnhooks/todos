import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { CommentId } from "../../../shared/types";
import type { CommentRepository } from "../../domain/contracts/comment-repository";

export class PurgeComment {
  readonly #comments: CommentRepository;
  readonly #issues: IssueRepository;
  readonly #history: History;
  readonly #tx: Transaction;
  readonly #clock: Clock;

  constructor(
    comments: CommentRepository,
    issues: IssueRepository,
    history: History,
    tx: Transaction,
    clock: Clock,
  ) {
    this.#comments = comments;
    this.#issues = issues;
    this.#history = history;
    this.#tx = tx;
    this.#clock = clock;
  }

  // execute removes a deleted comment for good and erases its changes. It
  // records nothing, since that change would name the comment it erases.
  // meta is checked so a bad reason is refused as on any write, though a
  // purge records nothing.
  execute(id: CommentId, meta: WriteMeta = {}): void {
    checkMeta(meta);
    this.#tx.run(() => {
      const comment = this.#comments.find(id);
      if (comment === null) {
        throw new NotFoundError(`Comment ${id} does not exist.`);
      }
      const issue = this.#issues.find(comment.issueId);
      if (issue === null) {
        throw new NotFoundError(`Issue ${comment.issueId} does not exist.`);
      }
      const touched = issue.touch(this.#clock.now());
      comment.assertDeleted();
      this.#history.erase({ comment: id });
      this.#comments.purge(comment);
      this.#issues.save(touched);
      this.#history.pruneEmpty();
    });
  }
}
