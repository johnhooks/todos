export type SqlValue = string | number | null;
export type Row = Record<string, SqlStorageValue>;

// Sql is the one place repositories touch Durable Object storage. Every call
// is synchronous, which is what lets a use case run inside transactionSync.
export class Sql {
  readonly #sql: SqlStorage;

  constructor(sql: SqlStorage) {
    this.#sql = sql;
  }

  // T is the caller's statement of the row's shape, which the SQL decides.
  all<T extends Row>(query: string, ...args: SqlValue[]): T[] {
    return this.#sql.exec<T>(query, ...args).toArray();
  }

  // eslint-disable-next-line @typescript-eslint/no-unnecessary-type-parameters -- as for all()
  one<T extends Row>(query: string, ...args: SqlValue[]): T | null {
    return this.all<T>(query, ...args)[0] ?? null;
  }

  // run returns the number of rows written.
  run(query: string, ...args: SqlValue[]): number {
    return this.#sql.exec(query, ...args).rowsWritten;
  }

  // insert runs an INSERT ... RETURNING id and returns that id.
  insert(query: string, ...args: SqlValue[]): number {
    const row = this.one<{ id: number }>(query, ...args);
    if (row === null) {
      throw new Error("insert returned no id");
    }
    return row.id;
  }
}
