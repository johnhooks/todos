import type { Sql } from "../../shared/infrastructure/sql";
import type { IssueId, Timestamp } from "../../shared/types";
import type { LinkRepository } from "../domain/contracts/link-repository";
import type { Link, LinkKind, ParsedLink } from "../types";

interface LinkRow {
  id: number;
  kind: LinkKind;
  ref: string;
  url: string;
  created_at: string;
}

export class SqliteLinkRepository implements LinkRepository {
  readonly #sql: Sql;

  constructor(sql: Sql) {
    this.#sql = sql;
  }

  find(issueId: IssueId, ref: string): Link | null {
    const row = this.#sql.one<LinkRow & Record<string, SqlStorageValue>>(
      "SELECT id, kind, ref, url, created_at FROM links WHERE issue_id = ? AND ref = ?",
      issueId,
      ref,
    );
    return row === null
      ? null
      : {
          id: row.id,
          issueId,
          kind: row.kind,
          ref: row.ref,
          url: row.url,
          createdAt: row.created_at as Timestamp,
        };
  }

  add(issueId: IssueId, link: ParsedLink, at: Timestamp): Link {
    const id = this.#sql.insert(
      "INSERT INTO links (issue_id, kind, ref, url, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id",
      issueId,
      link.kind,
      link.ref,
      link.url,
      at,
    );
    return { id, issueId, ...link, createdAt: at };
  }

  remove(link: Link): void {
    this.#sql.run("DELETE FROM links WHERE id = ?", link.id);
  }

  purgeIssues(issueIds: readonly IssueId[]): void {
    this.#sql.run(
      `DELETE FROM links WHERE issue_id IN (SELECT value FROM json_each(?))`,
      JSON.stringify(issueIds),
    );
  }
}
