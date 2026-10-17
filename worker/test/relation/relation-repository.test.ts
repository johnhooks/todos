import { describe, it } from "vitest";
import { SqliteRelationRepository } from "../../src/relation/infrastructure/sqlite-relation-repository";
import { Sql } from "../../src/shared/infrastructure/sql";
import { InMemoryRelationRepository } from "../support/in-memory-relation-repository";
import { inStorage } from "../support/storage";
import { relationRepositoryContract } from "./relation-repository.contract";

describe("SqliteRelationRepository", () => {
  for (const [name, check] of Object.entries(relationRepositoryContract)) {
    it(name, () =>
      inStorage((storage) => {
        const sql = new Sql(storage.sql);
        for (let i = 1; i <= 6; i++) {
          sql.run(
            "INSERT INTO issues (title, created_at, updated_at) VALUES (?, ?, ?)",
            `issue ${String(i)}`,
            "2026-10-14T09:00:00Z",
            "2026-10-14T09:00:00Z",
          );
        }
        check(new SqliteRelationRepository(sql));
      }),
    );
  }
});

describe("InMemoryRelationRepository", () => {
  for (const [name, check] of Object.entries(relationRepositoryContract)) {
    it(name, () => {
      check(new InMemoryRelationRepository());
    });
  }
});
