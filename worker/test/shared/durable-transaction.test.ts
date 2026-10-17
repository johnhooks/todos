import { describe, expect, it } from "vitest";
import { DurableTransaction } from "../../src/shared/infrastructure/durable-transaction";
import { Sql } from "../../src/shared/infrastructure/sql";
import { inStorage } from "../support/storage";

const labels = (sql: Sql) =>
  sql.all<{ name: string }>("SELECT name FROM labels ORDER BY id").map((r) => r.name);
const add = (sql: Sql, name: string) => sql.run("INSERT INTO labels (name) VALUES (?)", name);

describe("DurableTransaction", () => {
  it("commits what run writes", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      new DurableTransaction(storage).run(() => add(sql, "a"));
      expect(labels(sql)).toEqual(["a"]);
    });
  });

  it("rolls back everything when run throws", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      expect(() =>
        new DurableTransaction(storage).run(() => {
          add(sql, "a");
          throw new Error("rejected");
        }),
      ).toThrow("rejected");
      expect(labels(sql)).toEqual([]);
    });
  });

  it("rolls back an async callback instead of committing its first half", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      expect(() =>
        // @ts-expect-error Async callbacks are forbidden; exercise the runtime fallback.
        new DurableTransaction(storage).run(async () => {
          add(sql, "before the await");
          await Promise.resolve();
        }),
      ).toThrow(/synchronous/);
      expect(labels(sql)).toEqual([]);
    });
  });

  it("rolls back the outer run when an inner one fails, even if the error is caught", async () => {
    await inStorage((storage) => {
      const sql = new Sql(storage.sql);
      const tx = new DurableTransaction(storage);
      expect(() => {
        tx.run(() => {
          add(sql, "outer");
          try {
            tx.run(() => {
              add(sql, "inner");
              throw new Error("inner rejected");
            });
          } catch {
            // Carrying on would commit half of the inner run.
          }
        });
      }).toThrow(/nested transaction failed/);
      expect(labels(sql)).toEqual([]);
    });
  });

  it("runs after-commit work once the outermost run commits", async () => {
    await inStorage((storage) => {
      const tx = new DurableTransaction(storage);
      const ran: string[] = [];
      tx.run(() => {
        tx.run(() => {
          tx.afterCommit(() => ran.push("inner"));
        });
        expect(ran).toEqual([]);
        tx.afterCommit(() => ran.push("outer"));
      });
      expect(ran).toEqual(["inner", "outer"]);
      tx.afterCommit(() => ran.push("outside"));
      expect(ran).toEqual(["inner", "outer", "outside"]);
    });
  });

  it("drops after-commit work when the transaction rolls back", async () => {
    await inStorage((storage) => {
      const tx = new DurableTransaction(storage);
      const ran: string[] = [];
      expect(() =>
        tx.run(() => {
          tx.afterCommit(() => ran.push("never"));
          throw new Error("no");
        }),
      ).toThrow("no");
      tx.run(() => {
        tx.afterCommit(() => ran.push("next"));
      });
      expect(ran).toEqual(["next"]);
    });
  });
});
