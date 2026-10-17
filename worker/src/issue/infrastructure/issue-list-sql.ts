import { linkRef } from "../../link/domain/link-ref";
import type { HomeDir } from "../../link/types";
import type { ListSql, SqlSort } from "../../query/infrastructure/list-sql";
import { asciiLower, deletedField, searchIn, texts } from "../../query/infrastructure/sql-clauses";
import { priorityNumber } from "../domain/priority";
import type { Priority } from "../types";

// blockers selects the live open or waiting issues blocking i.
export const blockers = `SELECT r.issue_id FROM issue_relations r JOIN issues b ON b.id = r.issue_id
  WHERE r.related_id = i.id AND r.kind = 'blocks' AND b.deleted_at IS NULL
    AND b.status IN ('open', 'waiting')`;

const hasLabel =
  "SELECT 1 FROM issue_labels il JOIN labels l ON l.id = il.label_id WHERE il.issue_id = i.id AND l.name IN";

// issueSorts are the issue list's sorts; the detail orders sub-issues by the
// default one, so both read in the same order.
export const issueSorts = {
  priority: {
    expr: "i.priority",
    empty: "i.priority = 0",
    then: ["i.due_on IS NULL", "i.due_on", "i.created_at"],
  },
  due_on: { expr: "i.due_on", empty: "i.due_on IS NULL" },
  created_at: { expr: "i.created_at" },
  updated_at: { expr: "i.updated_at" },
  closed_at: { expr: "i.closed_at", empty: "i.closed_at IS NULL" },
  title: { expr: "i.title COLLATE NOCASE" },
  id: { expr: "i.id" },
} as const satisfies Record<string, SqlSort>;

// issueListSql is the SQL half of issueList. It is built per read because
// snoozed compares with today in the zone.
export function issueListSql(today: string, home: HomeDir): ListSql {
  return {
    fields: {
      status: { column: "i.status" },
      priority: { column: "i.priority", encode: (p) => priorityNumber(p as Priority) },
      project_id: { column: "i.project_id" },
      parent_id: { column: "i.parent_id" },
      // labels.name is NOCASE, and keeps it through IN.
      labels: {
        where: (op, values, args) => {
          const names = texts(values);
          if (op === "isAll") {
            // One expression whatever the count: the issue's labels among the
            // names, against how many distinct names were given.
            const distinct = new Set(names.map(asciiLower)).size;
            return `(SELECT count(*) FROM issue_labels il JOIN labels l ON l.id = il.label_id
                     WHERE il.issue_id = i.id AND l.name IN ${args.list(names)}) = ${args.value(distinct)}`;
          }
          const exists = `EXISTS (${hasLabel} ${args.list(names)})`;
          return op === "isNone" ? `NOT ${exists}` : exists;
        },
      },
      person: {
        where: (_op, values, args) => {
          const v = args.value(texts(values)[0] ?? "");
          return `(i.waiting_on = ${v} COLLATE NOCASE OR i.owed_to = ${v} COLLATE NOCASE)`;
        },
      },
      // A link matches by its ref, read from the value as removing one reads it.
      link: {
        encode: (v) => linkRef(v, home),
        where: (_op, values, args) =>
          `EXISTS (SELECT 1 FROM links k WHERE k.issue_id = i.id AND k.ref = ${args.value(texts(values)[0] ?? "")})`,
      },
      due_on: { column: "i.due_on" },
      created_at: { column: "i.created_at" },
      updated_at: { column: "i.updated_at" },
      closed_at: { column: "i.closed_at" },
      snoozed: {
        where: (_op, values, args) => {
          const t = args.value(today);
          const clauses = [...new Set(values)].map((v) =>
            v === true
              ? `(i.snoozed_until IS NOT NULL AND i.snoozed_until > ${t})`
              : `(i.snoozed_until IS NULL OR i.snoozed_until <= ${t})`,
          );
          return `(${clauses.join(" OR ")})`;
        },
      },
      blocked: {
        where: (_op, values) =>
          values[0] === true ? `EXISTS (${blockers})` : `NOT EXISTS (${blockers})`,
      },
      deleted: deletedField("i"),
    },
    sorts: issueSorts,
    id: "i.id",
    search: searchIn(["i.title", "i.notes"]),
  };
}
