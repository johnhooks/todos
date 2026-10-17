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
        check(new SqliteIssueRepository(new Sql(storage.sql)));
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
