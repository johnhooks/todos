// SqlArgs gathers a query's values into one JSON array, bound as ?1 and read
// by index. Durable Object SQLite allows 100 bound parameters, and a view may
// hold 5,000 values; this way a query holds one however many values it has,
// and still no value is ever written into the SQL text.
type Scalar = string | number | boolean | null;

export class SqlArgs {
  readonly #values: (Scalar | readonly Scalar[])[] = [];

  // value places one value and returns the SQL that reads it.
  value(v: Scalar): string {
    this.#values.push(v);
    return `json_extract(?1, '$[${String(this.#values.length - 1)}]')`;
  }

  // list places several values and returns a subquery of them, for IN.
  list(vs: readonly Scalar[]): string {
    this.#values.push(vs);
    return `(SELECT value FROM json_each(?1, '$[${String(this.#values.length - 1)}]'))`;
  }

  json(): string {
    return JSON.stringify(this.#values);
  }

  // bindFor is what to bind for one statement: the array when the statement
  // reads it, nothing when it does not, since an unused binding is refused.
  bindFor(statement: string): string[] {
    return statement.includes("?1") ? [this.json()] : [];
  }
}
