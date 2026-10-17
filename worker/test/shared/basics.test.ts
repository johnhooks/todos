import { describe, expect, it } from "vitest";
import { issueId, projectId } from "../../src/shared/domain/ids";
import { toTimestamp } from "../../src/shared/domain/time";
import { Sql } from "../../src/shared/infrastructure/sql";
import { SystemClock } from "../../src/shared/infrastructure/system-clock";
import { fails } from "../support/errors";
import { inStorage } from "../support/storage";

describe("ids", () => {
  it("are whole numbers above 0, naming the field otherwise", () => {
    expect(issueId(7)).toBe(7);
    expect(fails(() => issueId(0))).toMatchObject({ code: "invalid", field: "id" });
    expect(fails(() => issueId(2.5, "parent_id"))).toMatchObject({ field: "parent_id" });
    expect(fails(() => projectId(Number.MAX_SAFE_INTEGER + 2))).toMatchObject({
      field: "project_id",
    });
  });
});

describe("timestamps", () => {
  it("are UTC to the second", () => {
    expect(toTimestamp(new Date("2026-10-14T09:00:00.987+02:00"))).toBe("2026-10-14T07:00:00Z");
    expect(new SystemClock().now()).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/);
  });
});

describe("Sql", () => {
  it("returns inserted ids, the first row or null, and rows written", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      const a = sql.insert("INSERT INTO labels (name) VALUES (?) RETURNING id", "a");
      const b = sql.insert("INSERT INTO labels (name) VALUES (?) RETURNING id", "b");
      expect(b).toBe(a + 1);
      expect(sql.one("SELECT name FROM labels WHERE id = ?", a)).toEqual({ name: "a" });
      expect(sql.one("SELECT name FROM labels WHERE id = ?", 404)).toBeNull();
      expect(sql.run("DELETE FROM labels")).toBe(2);
    });
  });

  it("never reuses an id after a delete", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      const a = sql.insert("INSERT INTO labels (name) VALUES ('a') RETURNING id");
      sql.run("DELETE FROM labels");
      expect(sql.insert("INSERT INTO labels (name) VALUES ('b') RETURNING id")).toBe(a + 1);
    });
  });
});
