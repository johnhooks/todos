import type { Change } from "../../history/types";
import { InvalidError } from "../../shared/domain/invalid-error";
import type { IssueId } from "../../shared/types";
import type { RelationSide, StoredKind } from "../types";

const verbs: Record<RelationSide, string> = {
  blocks: "blocks",
  blocked_by: "is blocked by",
  related: "is related to",
  duplicate_of: "is a duplicate of",
  duplicated_by: "is duplicated by",
};

// sideOrder is how an issue's relations are listed.
export const sideOrder: readonly RelationSide[] = [
  "blocks",
  "blocked_by",
  "related",
  "duplicate_of",
  "duplicated_by",
];

export class Relation {
  readonly from: IssueId;
  readonly to: IssueId;
  readonly kind: StoredKind;

  private constructor(from: IssueId, to: IssueId, kind: StoredKind) {
    this.from = from;
    this.to = to;
    this.kind = kind;
  }

  // of reads "issue kind other" from issue's side into its stored spelling.
  // duplicated_by is read only: an issue is marked a duplicate from its own
  // side.
  static of(issue: IssueId, kind: string, other: IssueId): Relation {
    let rel: Relation;
    switch (kind) {
      case "blocks":
        rel = new Relation(issue, other, "blocks");
        break;
      case "blocked_by":
        rel = new Relation(other, issue, "blocks");
        break;
      case "related":
        rel = new Relation(
          Math.min(issue, other) as IssueId,
          Math.max(issue, other) as IssueId,
          "related",
        );
        break;
      case "duplicate_of":
        rel = new Relation(issue, other, "duplicate");
        break;
      default:
        throw new InvalidError(
          "kind",
          "A relation must be blocks, blocked_by, related or duplicate_of.",
        );
    }
    if (issue === other) {
      throw new InvalidError("related_id", "An issue cannot be related to itself.");
    }
    return rel;
  }

  static stored(from: IssueId, to: IssueId, kind: StoredKind): Relation {
    return new Relation(from, to, kind);
  }

  side(issue: IssueId): RelationSide {
    if (this.kind === "related") return "related";
    if (this.kind === "blocks") return issue === this.from ? "blocks" : "blocked_by";
    return issue === this.from ? "duplicate_of" : "duplicated_by";
  }

  other(issue: IssueId): IssueId {
    return issue === this.from ? this.to : this.from;
  }

  // phrase describes the relation from issue's side, for a message.
  phrase(issue: IssueId): string {
    return `Issue ${issue} ${verbs[this.side(issue)]} issue ${this.other(issue)}`;
  }

  // changes records the relation on each issue, from its own side.
  changes(kind: "relation_added" | "relation_removed"): Change[] {
    return [this.from, this.to].map((id) => ({
      kind,
      issueId: id,
      relatedId: this.other(id),
      fields: {
        relation: kind === "relation_added" ? [null, this.side(id)] : [this.side(id), null],
      },
    }));
  }
}
