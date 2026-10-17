import { Token } from "../shared/infrastructure/token";
import type { AddComment } from "./application/commands/add-comment";
import type { DeleteComment } from "./application/commands/delete-comment";
import type { PurgeComment } from "./application/commands/purge-comment";
import type { RestoreComment } from "./application/commands/restore-comment";
import type { CommentRepository } from "./domain/contracts/comment-repository";

export const commentTokens = {
  repository: new Token<CommentRepository>("comment.CommentRepository"),
  addComment: new Token<AddComment>("comment.AddComment"),
  deleteComment: new Token<DeleteComment>("comment.DeleteComment"),
  restoreComment: new Token<RestoreComment>("comment.RestoreComment"),
  purgeComment: new Token<PurgeComment>("comment.PurgeComment"),
};
