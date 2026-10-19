package httpapi

import "testing"

func TestLabelRoutes(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.add(`{"title":"one"}`)
	a.do("PUT", "/api/issues/1/labels/review", "")

	checkRoutes(t, a, []route{
		{"DELETE", "/api/issues/1/labels/review", "", 200, nil},
		{"GET", "/api/labels", "", 200, nil},
		{"GET", "/api/labels?x=1", "", 400, nil},
	})
}

func TestLabelScenarios(t *testing.T) {
	t.Parallel()
	a := newAPI(t)

	t.Run("label name with a slash", func(t *testing.T) {
		id := a.add(`{"title":"labelled"}`)
		r := a.do("PUT", "/api/issues/"+itoa(id)+"/labels/team%2Fbackend", "")
		if labels := r.field("labels").([]any); r.status != 200 || len(labels) != 1 || labels[0] != "team/backend" {
			t.Errorf("reply = %d %s", r.status, r.raw)
		}
	})
}
