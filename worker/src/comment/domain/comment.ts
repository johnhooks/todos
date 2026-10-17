import { ConflictError } from "../../shared/domain/conflict-error";
import { InvalidError } from "../../shared/domain/invalid-error";
import { blank, multiLine } from "../../shared/domain/text";
import type { CommentId, IssueId, Timestamp } from "../../shared/types";
import type { CommentState } from "../types";

// A comment is markdown added to an issue, never edited afterwards.
export function commentBody(value: string): string {
  const body = multiLine("body", "Comment", value, false);
  if (blank(body)) {
    throw new InvalidError("body", "A comment cannot be empty.");
  }
  return body;
}

// Comment is the write side of a stored comment: its body never changes, so
// all it can do is be deleted and restored.
export class Comment implements CommentState {
  readonly id: CommentId;
  readonly issueId: IssueId;
  readonly deletedAt: Timestamp | null;

  constructor(s: CommentState) {
    this.id = s.id;
    this.issueId = s.issueId;
    this.deletedAt = s.deletedAt;
  }

  delete(now: Timestamp): Comment {
    if (this.deletedAt !== null) {
      throw new ConflictError(`Comment ${this.id} is already deleted.`);
    }
    return new Comment({ id: this.id, issueId: this.issueId, deletedAt: now });
  }

  restore(): Comment {
    this.assertDeleted();
    return new Comment({ id: this.id, issueId: this.issueId, deletedAt: null });
  }

  assertDeleted(): void {
    if (this.deletedAt === null) {
      throw new ConflictError(`Comment ${this.id} is not deleted.`);
    }
  }
}
