import type { Sql } from "./sql";

export interface Migration {
  version: number;
  sql: string;
}

// migrate brings the database to the latest version, one transaction per
// migration with the version recorded inside it, so a failure leaves the
// database at the version before. It returns the version it ended at.
export function migrate(
  storage: DurableObjectStorage,
  sql: Sql,
  migrations: readonly Migration[],
): number {
  let current = currentVersion(sql);
  const latest = migrations.at(-1)?.version ?? 0;
  if (current > latest) {
    throw new Error(`database is at schema version ${current}, newer than this Worker's ${latest}`);
  }
  for (const m of migrations) {
    if (m.version <= current) {
      continue;
    }
    storage.transactionSync(() => {
      sql.run(m.sql);
      sql.run("DELETE FROM schema_version");
      sql.run("INSERT INTO schema_version (version) VALUES (?)", m.version);
    });
    current = m.version;
  }
  return current;
}

export function currentVersion(sql: Sql): number {
  const table = sql.one(
    "SELECT 1 AS found FROM sqlite_master WHERE type = 'table' AND name = 'schema_version'",
  );
  if (table === null) {
    return 0;
  }
  return sql.one<{ version: number }>("SELECT version FROM schema_version")?.version ?? 0;
}
