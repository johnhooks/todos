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
			"person": {Kind: query.ID, Ops: []query.Operator{query.OpIs},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					return "EXISTS (SELECT 1 FROM issue_people ip WHERE ip.issue_id = i.id AND ip.person_id = ?)", vals
				}},
			"link": {Kind: query.Text, Ops: []query.Operator{query.OpIs},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					return "EXISTS (SELECT 1 FROM links k WHERE k.issue_id = i.id AND k.ref = ?)", []any{links.Ref(vals[0].(string))}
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
			"today": {Kind: query.Bool, Ops: []query.Operator{query.OpIs},
				Where: func(_ query.Operator, vals []any) (string, []any) {
					if vals[0].(bool) {
						return "i.today_since IS NOT NULL", nil
					}
					return "i.today_since IS NULL", nil
				}},
			"deleted": deletedField("i"),
		},
		Sorts: map[string]query.SortKey{
			"priority":   {Expr: "i.priority", Empty: "i.priority = 0", Then: []string{"i.due_on IS NULL", "i.due_on", "i.created_at"}},
			"due_on":     {Expr: "i.due_on", Empty: "i.due_on IS NULL"},
			"created_at": {Expr: "i.created_at"},
			"updated_at": {Expr: "i.updated_at"},
			"closed_at":  {Expr: "i.closed_at", Empty: "i.closed_at IS NULL"},
			"title":      {Expr: "fold(i.title)"},
			"id":         {Expr: "i.id"},
		},
		DefaultSort: query.Sort{Field: "priority", Direction: query.Asc},
		ID:          "i.id",
		Search: func(text string) (string, []any) {
			like := "%" + escapeLike(fold(text)) + "%"
			return `(fold(i.title) LIKE ? ESCAPE '\' OR fold(i.notes) LIKE ? ESCAPE '\')`, []any{like, like}
		},
		Defaults: func(v query.View) []query.Filter {
			if listsDeleted(v) {
				return nil
			}
			return []query.Filter{
				query.IsAny("status", []string{"open", "waiting"}),
				query.Is("snoozed", false),
				query.Is("deleted", false),
			}
		},
		Location:   s.now().Location(),
		FormatTime: formatTime,
	}
}

// projectView is what listing projects allows.
func (s *Store) projectView() query.Definition {
	return query.Definition{
		Fields: map[string]query.Field{
			"status":     {Kind: query.Enum, Values: words(ProjectStatuses()), Ops: idOps, Column: "p.status"},
			"target_on":  {Kind: query.Date, Ops: dateOps, Nullable: true, Column: "p.target_on"},
			"created_at": {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "p.created_at"},
			"updated_at": {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "p.updated_at"},
			"closed_at":  {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "p.closed_at"},
			"deleted":    deletedField("p"),
		},
		Sorts: map[string]query.SortKey{
			"target_on":  {Expr: "p.target_on", Empty: "p.target_on IS NULL", Then: []string{"p.name_key"}},
			"name":       {Expr: "p.name_key"},
			"created_at": {Expr: "p.created_at"},
			"updated_at": {Expr: "p.updated_at"},
			"closed_at":  {Expr: "p.closed_at", Empty: "p.closed_at IS NULL"},
			"id":         {Expr: "p.id"},
		},
		DefaultSort: query.Sort{Field: "target_on", Direction: query.Asc},
		ID:          "p.id",
		Search: func(text string) (string, []any) {
			like := "%" + escapeLike(fold(text)) + "%"
			return `(p.name_key LIKE ? ESCAPE '\' OR fold(p.description) LIKE ? ESCAPE '\')`, []any{like, like}
		},
		Defaults: func(v query.View) []query.Filter {
			if listsDeleted(v) {
				return nil
			}
			return []query.Filter{
				query.IsAny("status", []string{string(ProjectActive), string(ProjectPaused)}),
				query.Is("deleted", false),
			}
		},
		Location:   s.now().Location(),
		FormatTime: formatTime,
	}
}

// personView is what listing people allows. An identity is compared by its
// key, so it matches however it was written; null matches people with none in
// that service.
func (s *Store) personView() query.Definition {
	fields := map[string]query.Field{
		"created_at": {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "p.created_at"},
		"updated_at": {Kind: query.DateTime, Ops: dateOps, Nullable: true, Column: "p.updated_at"},
		"deleted":    deletedField("p"),
	}
	for _, sv := range services {
		fields[sv.field] = query.Field{Kind: query.Text, Ops: []query.Operator{query.OpIs}, Nullable: true,
			Where: func(_ query.Operator, vals []any) (string, []any) {
				const has = "EXISTS (SELECT 1 FROM person_identities pi WHERE pi.person_id = p.id AND pi.service = ?"
				if len(vals) == 0 {
					return "NOT " + has + ")", []any{sv.name}
				}
				return has + " AND pi.value_key = ?)", []any{sv.name, sv.key(strings.TrimSpace(vals[0].(string)))}
			}}
	}
	return query.Definition{
		Fields: fields,
		Sorts: map[string]query.SortKey{
			"name":       {Expr: "p.name_key"},
			"created_at": {Expr: "p.created_at"},
			"updated_at": {Expr: "p.updated_at"},
			"id":         {Expr: "p.id"},
		},
		DefaultSort: query.Sort{Field: "name", Direction: query.Asc},
		ID:          "p.id",
		Search: func(text string) (string, []any) {
			like := "%" + escapeLike(fold(text)) + "%"
			return `(p.name_key LIKE ? ESCAPE '\' OR fold(p.notes) LIKE ? ESCAPE '\' OR EXISTS (SELECT 1 FROM person_identities pi
				WHERE pi.person_id = p.id AND pi.service = 'email' AND pi.value_key LIKE ? ESCAPE '\'))`, []any{like, like, like}
		},
		Defaults: func(v query.View) []query.Filter {
			if listsDeleted(v) {
				return nil
			}
			return []query.Filter{query.Is("deleted", false)}
		},
		Location:   s.now().Location(),
		FormatTime: formatTime,
	}
}

// deletedField filters on the deleted mark of the table aliased t.
func deletedField(t string) query.Field {
	return query.Field{Kind: query.Bool, Ops: []query.Operator{query.OpIs},
		Where: func(_ query.Operator, vals []any) (string, []any) {
			if vals[0].(bool) {
				return t + ".deleted_at IS NOT NULL", nil
			}
			return t + ".deleted_at IS NULL", nil
		}}
}

// listsDeleted reports whether v asks for deleted records only. They are
// listed to be restored or purged, so no other default applies.
func listsDeleted(v query.View) bool {
	for _, f := range v.Filters {
		if f.Field == "deleted" && f.Operator == query.OpIs && f.Value == true {
			return true
		}
	}
	return false
}

func words[T ~string](xs []T) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return out
}

func labelsWhere(op query.Operator, vals []any) (string, []any) {
	const has = "EXISTS (SELECT 1 FROM issue_labels il JOIN labels l ON l.id = il.label_id WHERE il.issue_id = i.id AND l.name_key "
	keys := make([]any, len(vals))
	for i, v := range vals {
		keys[i] = fold(v.(string))
	}
	vals = keys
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
