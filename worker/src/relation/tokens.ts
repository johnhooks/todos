import { Token } from "../shared/infrastructure/token";
import type { AddRelation } from "./application/commands/add-relation";
import type { RemoveRelation } from "./application/commands/remove-relation";
import type { RelationRepository } from "./domain/contracts/relation-repository";

export const relationTokens = {
  repository: new Token<RelationRepository>("relation.RelationRepository"),
  addRelation: new Token<AddRelation>("relation.AddRelation"),
  removeRelation: new Token<RemoveRelation>("relation.RemoveRelation"),
};
