package mcpserver

import (
	"context"
	jsonv2 "encoding/json/v2"
	"reflect"
	"strings"
	"testing"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

func (e *env) person(in store.NewPerson) int64 {
	e.t.Helper()
	p, err := e.st.CreatePerson(context.Background(), in)
	if err != nil {
		e.t.Fatal(err)
	}
	return p.ID
}

func names(r result) []string {
	var out []string
	for _, item := range r.get("items").([]any) {
		out = append(out, item.(map[string]any)["name"].(string))
	}
	return out
}

func TestListPeopleScenarios(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.person(store.NewPerson{Name: "Sam Lee", Emails: []string{"sam@example.com"}, Notes: "Owns the billing service", PrivateNotes: "Ready for a lead role"})
	e.person(store.NewPerson{Name: "Alex Kim"})
	jo := e.person(store.NewPerson{Name: "Jo Park"})
	if err := e.st.DeletePerson(context.Background(), jo); err != nil {
		t.Fatal(err)
	}

	t.Run("everyone", func(t *testing.T) {
		r := e.call("list_people", "")
		if r.isError || strings.Join(names(r), ",") != "Alex Kim,Sam Lee" {
			t.Fatalf("answered %s, want Alex Kim and Sam Lee", r.text)
		}
		for _, item := range r.get("items").([]any) {
			if _, ok := item.(map[string]any)["private_notes"]; ok {
				t.Errorf("item %v has private_notes", item)
			}
		}
	})

	t.Run("someone by email", func(t *testing.T) {
		r := e.call("list_people", `{"view":{"filters":[{"field":"email","operator":"is","value":"SAM@example.com"}]}}`)
		if r.isError || strings.Join(names(r), ",") != "Sam Lee" {
			t.Errorf("answered %s, want only Sam Lee", r.text)
		}
	})

	t.Run("a person without private notes", func(t *testing.T) {
		r := e.call("list_people", "")
		var fromAPI map[string]any
		w := e.serve("GET", "/api/people", "")
		if err := jsonv2.Unmarshal(w.Body.Bytes(), &fromAPI); err != nil {
			t.Fatal(err)
		}
		items := fromAPI["items"].([]any)
		for _, item := range items {
			delete(item.(map[string]any), "private_notes")
		}
		if !reflect.DeepEqual(r.structured, fromAPI) {
			t.Errorf("tool answered %s, the API without private notes %v", r.text, fromAPI)
		}
		if r.get("items").([]any)[1].(map[string]any)["notes"] != "Owns the billing service" {
			t.Errorf("Sam's notes are missing: %s", r.text)
		}
	})

	t.Run("fields named in the description", func(t *testing.T) {
		samples := map[string]any{
			"email": "sam@example.com", "github": "samlee", "linear_id": "0f8b2c4e-3d1a-4b5c-9e7f-1a2b3c4d5e6f",
			"slack_id": "U0123ABCD", "created_at": "2026-10-20", "updated_at": "2026-10-20", "deleted": true,
		}
		for _, f := range peopleFields {
			if !strings.Contains(listPeopleTool.Description, "- "+f.name+" (") {
				t.Errorf("the description does not name %s", f.name)
			}
			sample, ok := samples[f.name]
			if !ok {
				t.Errorf("no sample value for %s", f.name)
				continue
			}
			for _, op := range f.ops {
				value := sample
				if op == query.OpIs || op == query.OpIsNot {
					if _, date := sample.(string); date && strings.HasSuffix(f.name, "_at") {
						value = nil
					}
				}
				filter, _ := jsonv2.Marshal(query.Where(f.name, op, value))
				if r := e.call("list_people", `{"view":{"filters":[`+string(filter)+`]}}`); r.isError {
					t.Errorf("%s %s refused: %s", f.name, op, r.text)
				}
			}
		}
	})
}

func TestAddPersonScenarios(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.person(store.NewPerson{Name: "Sam Lee", Emails: []string{"sam@example.com"}})

	t.Run("Seeding from a roster", func(t *testing.T) {
		r := e.call("add_person", `{"name":"Alex Kim","email":["alex@example.com"],"notes":"Owns the billing service"}`)
		if r.isError || !reflect.DeepEqual(r.get("email"), []any{"alex@example.com"}) || r.get("notes") != "Owns the billing service" {
			t.Fatalf("answered %s", r.text)
		}
		if _, ok := r.structured["private_notes"]; ok {
			t.Errorf("result %s has private_notes", r.text)
		}
	})

	t.Run("Email already held", func(t *testing.T) {
		refused(t, e.call("add_person", `{"name":"Jo Park","email":["SAM@example.com"]}`), errs.PersonExists, "email")
		if _, err := e.st.PersonByName(context.Background(), "Jo Park"); err == nil {
			t.Error("the person was added")
		}
	})

	t.Run("private notes not taken", func(t *testing.T) {
		refused(t, e.call("add_person", `{"name":"Jo Park","private_notes":"Ready for a lead role"}`), errs.Invalid, "private_notes")
		if _, err := e.st.PersonByName(context.Background(), "Jo Park"); err == nil {
			t.Error("the person was added")
		}
	})
}

func TestUpdatePersonScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	e := newEnv(t)
	n := 0
	newSam := func() int64 {
		n++
		return e.person(store.NewPerson{Name: "Sam " + itoa(int64(n)), Notes: "Owns billing", PrivateNotes: "Ready for a lead role"})
	}
	update := func(id int64, fields string) result {
		return e.call("update_person", `{"id":`+itoa(id)+`,`+fields+`}`)
	}

	t.Run("Filling in an id", func(t *testing.T) {
		id := newSam()
		person, err := e.st.GetPerson(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		read := person.Revision
		r := update(id, `"slack_id":["u0123abcd"],"if_revision":`+itoa(read))
		if r.isError || !reflect.DeepEqual(r.get("slack_id"), []any{"U0123ABCD"}) || r.get("notes") != "Owns billing" {
			t.Fatalf("answered %s", r.text)
		}
		if p, _ := e.st.GetPerson(ctx, id); p.PrivateNotes != "Ready for a lead role" {
			t.Errorf("private notes = %q, want them kept", p.PrivateNotes)
		}
	})

	t.Run("notes from the version read", func(t *testing.T) {
		id := newSam()
		person, err := e.st.GetPerson(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		read := person.Revision
		r := update(id, `"notes":"Prefers calls","if_revision":`+itoa(read))
		if r.isError || r.get("notes") != "Prefers calls" || r.get("revision").(float64) <= float64(read) {
			t.Errorf("answered %s, want the notes and a greater revision", r.text)
		}
	})

	t.Run("notes changed since they were read", func(t *testing.T) {
		id := newSam()
		person, err := e.st.GetPerson(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		read := person.Revision
		if _, err := e.st.UpdatePerson(ctx, id, store.PersonPatch{Notes: ptr("The owner's edit")}); err != nil {
			t.Fatal(err)
		}
		refused(t, update(id, `"notes":"Prefers calls","if_revision":`+itoa(read)), errs.PersonStale, "if_revision")
		if p, _ := e.st.GetPerson(ctx, id); p.Notes != "The owner's edit" {
			t.Errorf("notes = %q, want the owner's edit kept", p.Notes)
		}
	})

	t.Run("notes without a read time", func(t *testing.T) {
		refused(t, update(newSam(), `"notes":"Prefers calls"`), errs.Invalid, "if_revision")
	})

	t.Run("Clearing an identity", func(t *testing.T) {
		id := e.person(store.NewPerson{Name: "Alex Kim", GitHubLogins: []string{"alexkim"}, SlackIDs: []string{"U0123ALEX"}})
		person, err := e.st.GetPerson(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		read := person.Revision
		r := update(id, `"github":null,"if_revision":`+itoa(read))
		if github, _ := r.get("github").([]any); r.isError || github == nil || len(github) != 0 || !reflect.DeepEqual(r.get("slack_id"), []any{"U0123ALEX"}) {
			t.Errorf("answered %s, want no GitHub login and the Slack id kept", r.text)
		}
	})

	t.Run("Ids without a read time", func(t *testing.T) {
		id := newSam()
		refused(t, update(id, `"github":["samlee"]`), errs.Invalid, "if_revision")
		if p, _ := e.st.GetPerson(ctx, id); len(p.GitHubLogins) != 0 {
			t.Errorf("GitHub logins = %q, want none", p.GitHubLogins)
		}
	})

	t.Run("null name", func(t *testing.T) {
		refused(t, update(newSam(), `"name":null`), errs.Invalid, "name")
	})
}

func ptr[T any](v T) *T { return &v }
