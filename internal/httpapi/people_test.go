package httpapi

import "testing"

func TestPeopleRoutes(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.do("POST", "/api/people", `{"name":"Jo Park"}`)

	checkRoutes(t, a, []route{
		{"GET", "/api/people", "", 200, nil},
		{"GET", "/api/people?status=live", "", 400, func(t *testing.T, r reply) {
			if r.field("error.field") != "status" {
				t.Errorf("reply = %s", r.raw)
			}
		}},
		{"POST", "/api/people", `{"name":"Sam Lee","github":"@samlee","email":"sam@example.com"}`, 201, func(t *testing.T, r reply) {
			if r.field("name") != "Sam Lee" || r.field("github") != "samlee" || r.field("linear_id") != "" || r.field("deleted_at") != nil {
				t.Errorf("person = %s", r.raw)
			}
		}},
		{"GET", "/api/people/2", "", 200, nil},
		{"PATCH", "/api/people/2", `{"github":null}`, 200, func(t *testing.T, r reply) {
			if r.field("github") != "" || r.field("email") != "sam@example.com" {
				t.Errorf("person = %s, want no GitHub login and the email kept", r.raw)
			}
		}},
		{"PATCH", "/api/people/2", `{"notes":"Owns billing","private_notes":"Lead role"}`, 200, func(t *testing.T, r reply) {
			if r.field("private_notes") != "Lead role" {
				t.Errorf("person = %s, want the private notes set", r.raw)
			}
		}},
		{"PATCH", "/api/people/2", `{"private_notes":null}`, 200, func(t *testing.T, r reply) {
			if r.field("private_notes") != "" || r.field("notes") != "Owns billing" {
				t.Errorf("person = %s, want no private notes and the notes kept", r.raw)
			}
		}},
		{"PATCH", "/api/people/2", `{"notes":"stale","if_updated_at":"2000-01-01T00:00:00Z"}`, 409, func(t *testing.T, r reply) {
			if r.field("error.code") != "person_stale" || r.field("error.field") != "if_updated_at" {
				t.Errorf("reply = %s", r.raw)
			}
			if got := a.do("GET", "/api/people/2", ""); got.field("notes") != "Owns billing" {
				t.Errorf("person = %s, want the notes unchanged", got.raw)
			}
		}},
		{"PATCH", "/api/people/2", `{"name":null}`, 400, func(t *testing.T, r reply) {
			if r.field("error.field") != "name" {
				t.Errorf("reply = %s", r.raw)
			}
		}},
		{"GET", "/api/people/named/SAM%20LEE", "", 200, nil},
		{"DELETE", "/api/people/1", "", 200, func(t *testing.T, r reply) {
			if r.field("deleted_at") == nil {
				t.Error("person not deleted")
			}
		}},
		{"POST", "/api/people/1/restore", "", 200, nil},
		{"DELETE", "/api/people/1", "", 200, nil},
		{"POST", "/api/people/1/purge", "", 204, nil},
		{"GET", "/api/people/1", "", 404, func(t *testing.T, r reply) {
			if r.field("error.code") != "person_not_found" {
				t.Errorf("reply = %s", r.raw)
			}
		}},
	})
}
