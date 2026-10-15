package store

import (
	"strings"

	"todos/internal/links"
	"todos/internal/query"
)

var (
	idOps   = []query.Operator{query.OpIs, query.OpIsNot, query.OpIsAny, query.OpIsNone}
	dateOps = []query.Operator{query.OpIs, query.OpIsNot, query.OpBefore, query.OpAfter, query.OpBeforeInc, query.OpAfterInc, query.OpOn}
)

// issueView is what listing issues allows. It is built per read because
// snoozed compares with today.
func (s *Store) issueView() query.Definition {
	today := s.today()
	snoozed := func(b bool) string {
		if b {
			return "(i.snoozed_until IS NOT NULL AND i.snoozed_until > ?)"
		}
		return "(i.snoozed_until IS NULL OR i.snoozed_until <= ?)"
	}
	return query.Definition{
		Fields: map[string]query.Field{
			"status": {Kind: query.Enum, Values: words(Statuses()), Ops: idOps, Column: "i.status"},
			"priority": {Kind: query.Enum, Values: words(Priorities()), Ops: idOps, Column: "i.priority",
				Encode: func(p string) any { return priorityNumbers[Priority(p)] }},
			"project_id": {Kind: query.ID, Ops: idOps, Nullable: true, Column: "i.project_id"},
			"parent_id":  {Kind: query.ID, Ops: idOps, Nullable: true, Column: "i.parent_id"},
			"labels": {Kind: query.Text, Ops: []query.Operator{query.OpIsAny, query.OpIsAll, query.OpIsNone},
				Where: labelsWhere},
			"person": {Kind: query.Text, Ops: []query.Operator{query.OpIs},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					return "(i.waiting_on = ? COLLATE NOCASE OR i.owed_to = ? COLLATE NOCASE)", []any{vals[0], vals[0]}
				}},
			"link": {Kind: query.Text, Ops: []query.Operator{query.OpIs},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					ref := vals[0].(string)
					if parsed, err := links.Parse(ref); err == nil {
						ref = parsed.Ref
					}
					return "EXISTS (SELECT 1 FROM links k WHERE k.issue_id = i.id AND k.ref = ?)", []any{ref}
				}},
			"due_on":     {Kind: query.Date, Ops: dateOps, Nullable: true, Column: "i.due_on"},
			"created_at": {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "i.created_at"},
			"updated_at": {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "i.updated_at"},
			"closed_at":  {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "i.closed_at"},
			"snoozed": {Kind: query.Bool, Ops: []query.Operator{query.OpIs, query.OpIsAny},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					var clauses []string
					var args []any
					for _, v := range vals {
						clauses, args = append(clauses, snoozed(v.(bool))), append(args, today)
					}
					return "(" + strings.Join(clauses, " OR ") + ")", args
				}},
			"blocked": {Kind: query.Bool, Ops: []query.Operator{query.OpIs},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					has := "EXISTS (SELECT 1 FROM issue_relations r JOIN issues b ON b.id = r.issue_id WHERE r.related_id = i.id AND " + blocking + ")"
					if vals[0].(bool) {
						return has, nil
					}
					return "NOT " + has, nil
				}},
			"deleted": {Kind: query.Bool, Ops: []query.Operator{query.OpIs},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					if vals[0].(bool) {
						return "i.deleted_at IS NOT NULL", nil
					}
					return "i.deleted_at IS NULL", nil
				}},
		},
		Sorts: map[string]query.SortKey{
			"priority":   {Expr: "i.priority", Empty: "i.priority = 0", Then: []string{"i.due_on IS NULL", "i.due_on", "i.created_at"}},
			"due_on":     {Expr: "i.due_on", Empty: "i.due_on IS NULL"},
			"created_at": {Expr: "i.created_at"},
			"updated_at": {Expr: "i.updated_at"},
			"closed_at":  {Expr: "i.closed_at", Empty: "i.closed_at IS NULL"},
			"title":      {Expr: "i.title COLLATE NOCASE"},
			"id":         {Expr: "i.id"},
		},
		DefaultSort: query.Sort{Field: "priority", Direction: query.Asc},
		ID:          "i.id",
		Search: func(text string) (string, []any) {
			like := "%" + escapeLike(text) + "%"
			return `(i.title LIKE ? ESCAPE '\' OR i.notes LIKE ? ESCAPE '\')`, []any{like, like}
		},
		Defaults: func(v query.View) []query.Filter {
			deleted := query.Is("deleted", false)
			// Deleted issues are listed to be restored or purged, so every
			// status and snooze is wanted.
			for _, f := range v.Filters {
				if f.Field == "deleted" && f.Operator == query.OpIs && f.Value == true {
					return nil
				}
			}
			return []query.Filter{
				query.IsAny("status", []string{"open", "waiting"}),
				query.Is("snoozed", false),
				deleted,
			}
		},
		Location:   s.now().Location(),
		FormatTime: formatTime,
	}
}

func words[T ~string](xs []T) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return out
}

func labelsWhere(op query.Operator, vals []any) (string, []any) {
	const has = "EXISTS (SELECT 1 FROM issue_labels il JOIN labels l ON l.id = il.label_id WHERE il.issue_id = i.id AND l.name "
	switch op {
	case query.OpIsAll:
		clauses := make([]string, len(vals))
		for i := range vals {
			clauses[i] = has + "= ?)"
		}
		return "(" + strings.Join(clauses, " AND ") + ")", vals
	case query.OpIsNone:
		return "NOT " + has + "IN (" + placeholders(len(vals)) + "))", vals
	default:
		return has + "IN (" + placeholders(len(vals)) + "))", vals
	}
}
