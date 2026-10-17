import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { CommentId, IssueId } from "../../../shared/types";
import type { CommentRepository } from "../../domain/contracts/comment-repository";

export class RestoreComment {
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

  // execute shows a deleted comment again, on a live issue.
  // execute returns the comment's issue.
  execute(id: CommentId, meta: WriteMeta = {}): IssueId {
    const checked = checkMeta(meta);
    return this.#tx.run(() => {
      const comment = this.#comments.find(id);
      if (comment === null) {
        throw new NotFoundError(`Comment ${id} does not exist.`);
      }
      const issue = this.#issues.find(comment.issueId);
      if (issue === null) {
        throw new NotFoundError(`Issue ${comment.issueId} does not exist.`);
      }
      const now = this.#clock.now();
      const touched = issue.touch(now);
      this.#comments.save(comment.restore());
      this.#issues.save(touched);
      this.#history.record("restore_comment", now, checked, [
        { kind: "comment_restored", issueId: issue.id, commentId: id },
      ]);
      return issue.id;
    });
  }
}
