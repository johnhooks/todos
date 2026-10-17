import { Token } from "../shared/infrastructure/token";
import type { AddComment } from "./application/commands/add-comment";
import type { CommentRepository } from "./domain/contracts/comment-repository";

export const commentTokens = {
  repository: new Token<CommentRepository>("comment.CommentRepository"),
  addComment: new Token<AddComment>("comment.AddComment"),
};
