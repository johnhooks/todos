import { describe, it } from "vitest";
import { SqliteIssueRepository } from "../../src/issue/infrastructure/sqlite-issue-repository";
import { Sql } from "../../src/shared/infrastructure/sql";
import { InMemoryIssueRepository } from "../support/in-memory-issue-repository";
import { inStorage } from "../support/storage";
import { issueRepositoryContract } from "./issue-repository.contract";

describe("SqliteIssueRepository", () => {
  for (const [name, check] of Object.entries(issueRepositoryContract)) {
    it(name, () =>
      inStorage((storage) => {
        const sql = new Sql(storage.sql);
        // Foreign keys hold, so the projects a case names exist.
        for (const name of ["one", "two", "three"]) {
          sql.run(
            "INSERT INTO projects (name, created_at, updated_at) VALUES (?, ?, ?)",
            name,
            "2026-10-14T09:00:00Z",
            "2026-10-14T09:00:00Z",
          );
        }
        check(new SqliteIssueRepository(sql));
      }),
    );
  }
});

describe("InMemoryIssueRepository", () => {
  for (const [name, check] of Object.entries(issueRepositoryContract)) {
    it(name, () => {
      check(new InMemoryIssueRepository());
    });
  }
});
