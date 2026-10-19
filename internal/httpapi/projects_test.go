package httpapi

import "testing"

func TestProjectRoutes(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.do("POST", "/api/projects", `{"name":"Launch"}`)

	checkRoutes(t, a, []route{
		{"GET", "/api/projects", "", 200, nil},
		{"POST", "/api/projects", `{"name":"Next","target_on":"2026-12-01"}`, 201, nil},
		{"GET", "/api/projects/1", "", 200, nil},
		{"PATCH", "/api/projects/1", `{"status":"paused"}`, 200, nil},
		{"GET", "/api/projects/named/LAUNCH", "", 200, nil},
		{"DELETE", "/api/projects/2", "", 200, nil},
		{"POST", "/api/projects/2/restore", "", 200, nil},
	})
}
