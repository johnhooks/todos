package httpapi

import "testing"

func TestCreateStatus(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ path, required, defaultStatus, explicit string }{
		{"/api/issues", `"title":"probe"`, "open", "done"},
		{"/api/projects", `"name":"probe"`, "active", "paused"},
	} {
		for _, status := range []string{"null", "", `"` + tt.explicit + `"`} {
			t.Run(tt.path+"/"+status, func(t *testing.T) {
				t.Parallel()
				a := newAPI(t)
				body := "{" + tt.required
				if status != "" {
					body += `,"status":` + status
				}
				body += "}"
				r := a.do("POST", tt.path, body)
				if status == "null" {
					if r.status != 400 || r.field("error.field") != "status" {
						t.Errorf("null status: %d %s", r.status, r.raw)
					}
					h := a.do("GET", "/api/history", "")
					if h.field("total") != float64(0) {
						t.Errorf("rejected create wrote history: %s", h.raw)
					}
					return
				}
				want := tt.defaultStatus
				if status != "" {
					want = tt.explicit
				}
				if r.status != 201 || r.field("status") != want {
					t.Errorf("create: %d %s, want %s", r.status, r.raw, want)
				}
			})
		}
	}
}
