package httpapi

import "testing"

func TestRelationRoutes(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.add(`{"title":"one"}`)
	two := a.add(`{"title":"two"}`)

	checkRoutes(t, a, []route{
		{"POST", "/api/issues/1/relations", `{"kind":"blocks","issue_id":` + itoa(two) + `}`, 201, func(t *testing.T, r reply) {
			if rels := r.field("relations").([]any); len(rels) != 1 {
				t.Errorf("relations = %v", rels)
			}
		}},
		{"DELETE", "/api/issues/1/relations/2", "", 200, nil},
	})
}
