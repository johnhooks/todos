import { Token } from "../shared/infrastructure/token";
import type { AddLink } from "./application/commands/add-link";
import type { RemoveLink } from "./application/commands/remove-link";
import type { LinkRepository } from "./domain/contracts/link-repository";
import type { HomeDir } from "./types";

export const linkTokens = {
  home: new Token<HomeDir>("link.HomeDir"),
  repository: new Token<LinkRepository>("link.LinkRepository"),
  addLink: new Token<AddLink>("link.AddLink"),
  removeLink: new Token<RemoveLink>("link.RemoveLink"),
};
