import type { History } from "../../../history/domain/contracts/history";
import { checkMeta } from "../../../history/domain/write-meta";
import type { WriteMeta } from "../../../history/types";
import type { IssueRepository } from "../../../issue/domain/contracts/issue-repository";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Transaction } from "../../../shared/domain/contracts/transaction";
import { NotFoundError } from "../../../shared/domain/not-found-error";
import type { CommentId, IssueId } from "../../../shared/types";
import { commentBody } from "../../domain/comment";
import type { CommentRepository } from "../../domain/contracts/comment-repository";

export class AddComment {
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

  execute(issueId: IssueId, body: string, meta: WriteMeta = {}): CommentId {
    const checked = checkMeta(meta);
    const text = commentBody(body);
    return this.#tx.run(() => {
      const issue = this.#issues.find(issueId);
      if (issue === null) {
        throw new NotFoundError(`Issue ${issueId} does not exist.`);
      }
      const now = this.#clock.now();
      // A comment moves the issue's updated time but never its notes.
      this.#issues.save(issue.touch(now));
      const id = this.#comments.add(issueId, text, now);
      this.#history.record("add_comment", now, checked, [
        { kind: "comment_added", issueId, commentId: id },
      ]);
      return id;
    });
  }
}
