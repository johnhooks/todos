import { describe, expect, it } from "vitest";
import { currentVersion, migrate } from "../../src/shared/infrastructure/migrations";
import { schema } from "../../src/shared/infrastructure/schema";
import { Sql } from "../../src/shared/infrastructure/sql";
import { inStorage } from "../support/storage";
import { withWorkspace } from "../support/workspace";

const tables = (sql: Sql) =>
  sql
    .all<{ name: string }>(
      "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE '\\_%' ESCAPE '\\' ORDER BY name",
    )
    .map((r) => r.name);

describe("schema migrations", () => {
  it("bring a new database to the latest version", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      expect(currentVersion(sql)).toBe(1);
      expect(tables(sql)).toEqual([
        "changes",
        "changesets",
        "comments",
        "issue_labels",
        "issue_relations",
        "issues",
        "labels",
        "links",
        "projects",
        "schema_version",
        "sqlite_sequence",
      ]);
    });
  });

  it("run nothing on a restart", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      // Migration 1 would fail on its existing tables if it ran again.
      expect(migrate(storage, sql, schema)).toBe(1);
    });
  });

  it("leave nothing of a failed migration", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      const broken = [
        ...schema,
        { version: 2, sql: "CREATE TABLE extra (x INTEGER); INSERT INTO nowhere VALUES (1);" },
      ];
      expect(() => migrate(storage, sql, broken)).toThrow(/nowhere/);
      expect(currentVersion(sql)).toBe(1);
      expect(tables(sql)).not.toContain("extra");
    });
  });

  it("refuse a database newer than the Worker, failing every request", async () => {
    await withWorkspace(
      (ws, log) => {
        expect(ws.health()).toEqual({
          ok: false,
          error: { code: "internal", message: "Something went wrong; details are in the log." },
        });
        expect(log.entries.map((e) => [e.level, e.message, e.context.op])).toEqual([
          ["critical", "workspace could not start", undefined],
          ["error", "operation failed", "health"],
        ]);
        expect(String(log.entries[0]?.context.exception)).toContain("schema version 99");
      },
      {
        setUp: (storage) => {
          storage.sql.exec("UPDATE schema_version SET version = 99");
        },
      },
    );
  });
});
