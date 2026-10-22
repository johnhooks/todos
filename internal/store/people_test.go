package store

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

func mustPerson(t *testing.T, s *Store, in NewPerson) Person {
	t.Helper()
	p, err := s.CreatePerson(context.Background(), in)
	if err != nil {
		t.Fatalf("CreatePerson(%q) error = %v", in.Name, err)
	}
	return p
}

// identityLists returns p's identities, in the order of services.
func identityLists(p Person) [len(services)][]string {
	var out [len(services)][]string
	for i, l := range p.lists() {
		out[i] = *l
	}
	return out
}

func personIDs(people []Person) []int64 {
	out := []int64{}
	for _, p := range people {
		out = append(out, p.ID)
	}
	return out
}

func TestCreatePerson(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("New person", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: " Sam Lee "})
		if p.Name != "Sam Lee" || !reflect.DeepEqual(identityLists(p), identityLists(Person{})) || p.Notes != "" {
			t.Errorf("got %+v", p)
		}
	})

	tests := []struct {
		name      string
		in        NewPerson
		wantErr   error
		wantField string
	}{
		{name: "duplicate name", in: NewPerson{Name: "sam lee"}, wantErr: errs.PersonExists, wantField: "name"},
		{name: "duplicate name with accents", in: NewPerson{Name: "ÉLODIE"}, wantErr: errs.PersonExists, wantField: "name"},
		{name: "name of digits", in: NewPerson{Name: "42"}, wantErr: errs.Invalid, wantField: "name"},
		{name: "empty name", in: NewPerson{Name: " "}, wantErr: errs.Invalid, wantField: "name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			mustPerson(t, s, NewPerson{Name: "Sam Lee"})
			mustPerson(t, s, NewPerson{Name: "élodie"})
			_, err := s.CreatePerson(ctx, tt.in)
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if n := count(t, s, `SELECT COUNT(*) FROM people`); n != 2 {
				t.Errorf("people stored = %d, want 2", n)
			}
		})
	}
}

// TestIdentities runs each identity rule through creating a person beside
// Sam, who holds one of each.
func TestIdentities(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const linear = "0f8b2c4e-3d1a-4b5c-9e7f-1a2b3c4d5e6f"

	tests := []struct {
		name      string
		in        NewPerson
		want      Person // the identities stored
		wantErr   error
		wantField string
	}{
		{name: "email held by another person", in: NewPerson{Emails: []string{"alex@example.com", "SAM@example.com"}}, wantErr: errs.PersonExists, wantField: "email"},
		{name: "email without an at sign", in: NewPerson{Emails: []string{"alex.example.com"}}, wantErr: errs.Invalid, wantField: "email"},
		{name: "email with nothing before the at sign", in: NewPerson{Emails: []string{"@example.com"}}, wantErr: errs.Invalid, wantField: "email"},
		{name: "email with two at signs", in: NewPerson{Emails: []string{"alex@kim@example.com"}}, wantErr: errs.Invalid, wantField: "email"},
		{name: "email with a space", in: NewPerson{Emails: []string{"alex kim@example.com"}}, wantErr: errs.Invalid, wantField: "email"},
		{name: "empty email in a list", in: NewPerson{Emails: []string{"alex@example.com", " "}}, wantErr: errs.Invalid, wantField: "email"},
		{name: "email kept as written", in: NewPerson{Emails: []string{" Alex@Example.com "}}, want: Person{Emails: []string{"Alex@Example.com"}}},
		// Given against key order and case-sensitive order alike.
		{name: "Two emails", in: NewPerson{Emails: []string{"Alex@work.example", "alex@home.example"}},
			want: Person{Emails: []string{"alex@home.example", "Alex@work.example"}}},
		{name: "github login written with an at sign", in: NewPerson{GitHubLogins: []string{"@alexkim"}}, want: Person{GitHubLogins: []string{"alexkim"}}},
		{name: "One login given twice", in: NewPerson{GitHubLogins: []string{"AlexKim", "@alexkim"}}, want: Person{GitHubLogins: []string{"AlexKim"}}},
		{name: "github login held ignoring case", in: NewPerson{GitHubLogins: []string{"SamLee"}}, wantErr: errs.PersonExists, wantField: "github"},
		{name: "github login of 39 characters", in: NewPerson{GitHubLogins: []string{strings.Repeat("a", 39)}}, want: Person{GitHubLogins: []string{strings.Repeat("a", 39)}}},
		{name: "github login of 40 characters", in: NewPerson{GitHubLogins: []string{strings.Repeat("a", 40)}}, wantErr: errs.Invalid, wantField: "github"},
		{name: "github login with two hyphens together", in: NewPerson{GitHubLogins: []string{"alex--kim"}}, wantErr: errs.Invalid, wantField: "github"},
		{name: "github login ending in a hyphen", in: NewPerson{GitHubLogins: []string{"alex-"}}, wantErr: errs.Invalid, wantField: "github"},
		{name: "not a linear id", in: NewPerson{LinearIDs: []string{"abc"}}, wantErr: errs.Invalid, wantField: "linear_id"},
		{name: "linear id in capitals", in: NewPerson{LinearIDs: []string{"1A2B3C4D-0000-4000-8000-00000000000A"}}, want: Person{LinearIDs: []string{"1a2b3c4d-0000-4000-8000-00000000000a"}}},
		{name: "linear id held by another person", in: NewPerson{LinearIDs: []string{strings.ToUpper(linear)}}, wantErr: errs.PersonExists, wantField: "linear_id"},
		{name: "slack id in lower case", in: NewPerson{SlackIDs: []string{"w0123abcd"}}, want: Person{SlackIDs: []string{"W0123ABCD"}}},
		{name: "slack id of a channel", in: NewPerson{SlackIDs: []string{"C0123ABCD"}}, wantErr: errs.Invalid, wantField: "slack_id"},
		{name: "slack id held by another person", in: NewPerson{SlackIDs: []string{"u0123abcd"}}, wantErr: errs.PersonExists, wantField: "slack_id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			mustPerson(t, s, NewPerson{Name: "Sam Lee", Emails: []string{"sam@example.com"}, GitHubLogins: []string{"samlee"},
				LinearIDs: []string{linear}, SlackIDs: []string{"U0123ABCD"}})
			in := tt.in
			in.Name = "Alex Kim"
			p, err := s.CreatePerson(ctx, in)
			if !errors.Is(err, tt.wantErr) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want %v naming %q", err, errs.FieldOf(err), tt.wantErr, tt.wantField)
			}
			if err != nil {
				if n := count(t, s, `SELECT COUNT(*) FROM people`); n != 1 {
					t.Errorf("people stored = %d, want Sam alone", n)
				}
				return
			}
			if got, want := identityLists(p), identityLists(tt.want); !reflect.DeepEqual(got, want) {
				t.Errorf("identities = %q, want %q", got, want)
			}
		})
	}
}

func TestUpdatePerson(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("Clearing an identity", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee", GitHubLogins: []string{"samlee"}, Emails: []string{"sam@example.com"}})
		got, err := s.UpdatePerson(ctx, p.ID, PersonPatch{GitHubLogins: &[]string{}})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.GitHubLogins) != 0 || !slices.Equal(got.Emails, []string{"sam@example.com"}) {
			t.Errorf("got %+v, want no GitHub login and the email kept", got)
		}
	})

	t.Run("Adding a second email", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee", GitHubLogins: []string{"samlee"}, Emails: []string{"sam@example.com"}})
		got, err := s.UpdatePerson(ctx, p.ID, PersonPatch{Emails: &[]string{"sam@example.com", "sam@home.example"}})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Emails, []string{"sam@example.com", "sam@home.example"}) || !slices.Equal(got.GitHubLogins, []string{"samlee"}) {
			t.Errorf("got %+v, want both emails and the GitHub login kept", got)
		}
	})

	t.Run("Respelling an email", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee", Emails: []string{"sam@example.com"}})
		got, err := s.UpdatePerson(ctx, p.ID, PersonPatch{Emails: &[]string{"Sam@Example.com"}})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Emails, []string{"Sam@Example.com"}) {
			t.Errorf("emails = %q, want the one email Sam@Example.com", got.Emails)
		}
	})

	t.Run("renaming to a name in use", func(t *testing.T) {
		s, _ := newTestStore(t)
		mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		p := mustPerson(t, s, NewPerson{Name: "Alex Kim"})
		_, err := s.UpdatePerson(ctx, p.ID, PersonPatch{Name: ptr("SAM LEE")})
		if !errors.Is(err, errs.PersonExists) || errs.FieldOf(err) != "name" {
			t.Fatalf("error = %v (field %q), want person_exists naming name", err, errs.FieldOf(err))
		}
		if got, _ := s.GetPerson(ctx, p.ID); got.Name != "Alex Kim" {
			t.Errorf("name = %q, want it unchanged", got.Name)
		}
	})

	t.Run("an update that changes nothing", func(t *testing.T) {
		s, c := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee", GitHubLogins: []string{"samlee"}, Emails: []string{"sam@home.example", "Sam@work.example"}})
		before := changesetCount(t, s)
		c.advance(time.Minute)
		// The emails in another order, which sorts differently by case.
		got, err := s.UpdatePerson(ctx, p.ID, PersonPatch{Name: ptr("Sam Lee"), GitHubLogins: &[]string{"@samlee"},
			Emails: &[]string{"Sam@work.example", "sam@home.example"}})
		if err != nil {
			t.Fatal(err)
		}
		if !got.UpdatedAt.Equal(p.UpdatedAt) || changesetCount(t, s) != before {
			t.Errorf("updated at %v with %d changesets, want %v and %d", got.UpdatedAt, changesetCount(t, s), p.UpdatedAt, before)
		}
	})
}

func TestUpdatePersonFromTheVersionRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("person changed since it was read", func(t *testing.T) {
		s, c := newTestStore(t)
		read := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		c.advance(time.Minute)
		if _, err := s.UpdatePerson(ctx, read.ID, PersonPatch{Notes: ptr("Owns billing")}); err != nil {
			t.Fatal(err)
		}
		before := changesetCount(t, s)
		_, err := s.UpdatePerson(ctx, read.ID, PersonPatch{Notes: ptr("Prefers calls"), IfUpdatedAt: &read.UpdatedAt})
		if !errors.Is(err, errs.PersonStale) || errs.FieldOf(err) != "if_updated_at" {
			t.Fatalf("error = %v (field %q), want person_stale naming if_updated_at", err, errs.FieldOf(err))
		}
		if got, _ := s.GetPerson(ctx, read.ID); got.Notes != "Owns billing" || changesetCount(t, s) != before {
			t.Errorf("notes = %q with %d changesets, want the edit kept and %d", got.Notes, changesetCount(t, s), before)
		}
		// A stale patch is refused even when it would change nothing.
		if _, err := s.UpdatePerson(ctx, read.ID, PersonPatch{IfUpdatedAt: &read.UpdatedAt}); !errors.Is(err, errs.PersonStale) {
			t.Errorf("empty UpdatePerson() error = %v, want person_stale", err)
		}
	})

	t.Run("person unchanged since it was read", func(t *testing.T) {
		s, c := newTestStore(t)
		read := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		c.advance(time.Minute)
		elsewhere := read.UpdatedAt.In(time.FixedZone("UTC+5", 5*60*60))
		got, err := s.UpdatePerson(ctx, read.ID, PersonPatch{Notes: ptr("Prefers calls"), IfUpdatedAt: &elsewhere})
		if err != nil || got.Notes != "Prefers calls" {
			t.Errorf("UpdatePerson() = %q, %v; want the notes set", got.Notes, err)
		}
	})
}

func TestPersonView(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	sam := mustPerson(t, s, NewPerson{Name: "sam Lee", GitHubLogins: []string{"samlee"}, Emails: []string{"sam@example.com", "sam@home.example"},
		Notes: "Quarterly goals: ship billing"})
	alex := mustPerson(t, s, NewPerson{Name: "Alex Kim", SlackIDs: []string{"U0123ABCD"}, PrivateNotes: "Moving teams in the reorg"})
	jo := mustPerson(t, s, NewPerson{Name: "Jo Park"})
	if err := s.DeletePerson(ctx, jo.ID); err != nil {
		t.Fatal(err)
	}
	jo, _ = s.GetPerson(ctx, jo.ID)

	tests := []struct {
		name string
		view query.View
		want []Person
	}{
		{name: "Find by an identity", view: query.View{Filters: []query.Filter{query.Is("github", "@SamLee")}}, want: []Person{sam}},
		{name: "Find by a second email", view: query.View{Filters: []query.Filter{query.Is("email", "SAM@home.example")}}, want: []Person{sam}},
		{name: "find by a slack id as written", view: query.View{Filters: []query.Filter{query.Is("slack_id", "u0123abcd")}}, want: []Person{alex}},
		{name: "no email", view: query.View{Filters: []query.Filter{query.Is("email", nil)}}, want: []Person{alex}},
		{name: "No identity in a service", view: query.View{Filters: []query.Filter{query.Is("slack_id", nil)}}, want: []Person{sam}},
		{name: "Search in notes", view: query.View{Search: "quarterly"}, want: []Person{sam}},
		{name: "search in a second email", view: query.View{Search: "HOME.example"}, want: []Person{sam}},
		{name: "search leaves out private notes", view: query.View{Search: "reorg"}, want: []Person{}},
		{name: "deleted", view: query.View{Filters: []query.Filter{query.Is("deleted", true)}}, want: []Person{jo}},
		{name: "sort by name descending", view: query.View{Sort: &query.Sort{Field: "name", Direction: query.Desc}}, want: []Person{sam, alex}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, err := s.ListPeople(ctx, tt.view)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(personIDs(page.Items), personIDs(tt.want)) {
				t.Errorf("people = %v, want %v", names(page.Items), names(tt.want))
			}
		})
	}

	t.Run("default list", func(t *testing.T) {
		page, err := s.ListPeople(ctx, query.View{})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(page.Items, []Person{alex, sam}) {
			t.Errorf("people = %v, want Alex Kim and sam Lee", names(page.Items))
		}
		want := query.View{Filters: []query.Filter{query.Is("deleted", false)}, Sort: &query.Sort{Field: "name", Direction: query.Asc}}
		if v := page.View; len(v.Filters) != 1 || v.Filters[0] != want.Filters[0] || v.Sort == nil || *v.Sort != *want.Sort {
			t.Errorf("view = %+v, want deleted is false sorted by name", v)
		}
	})
}

func names(people []Person) []string {
	out := make([]string, len(people))
	for i, p := range people {
		out[i] = p.Name
	}
	return out
}

func TestFindPerson(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	p := mustPerson(t, s, NewPerson{Name: "Sam Lee", Emails: []string{"sam@example.com", "sam@home.example"}, SlackIDs: []string{"U0123ABCD"}})
	if err := s.DeletePerson(ctx, p.ID); err != nil {
		t.Fatal(err)
	}

	t.Run("find by name", func(t *testing.T) {
		got, err := s.PersonByName(ctx, "SAM LEE")
		if err != nil || got.ID != p.ID || got.DeletedAt.IsZero() ||
			!slices.Equal(got.Emails, []string{"sam@example.com", "sam@home.example"}) || !slices.Equal(got.SlackIDs, []string{"U0123ABCD"}) {
			t.Errorf("PersonByName() = %+v, %v; want deleted person %d with their ids", got, err, p.ID)
		}
	})
	t.Run("missing name", func(t *testing.T) {
		if _, err := s.PersonByName(ctx, "Nobody"); !errors.Is(err, errs.PersonNotFound) {
			t.Errorf("error = %v, want person_not_found", err)
		}
	})
	t.Run("missing id", func(t *testing.T) {
		if _, err := s.GetPerson(ctx, 99); !errors.Is(err, errs.PersonNotFound) {
			t.Errorf("error = %v, want person_not_found", err)
		}
	})
}

func TestDeletePerson(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("purging a person", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee", SlackIDs: []string{"U0123ABCD"}})
		if err := s.DeletePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetPerson(ctx, p.ID); !errors.Is(err, errs.PersonNotFound) {
			t.Errorf("GetPerson() error = %v, want person_not_found", err)
		}
		mustPerson(t, s, NewPerson{Name: "Sam Lee", SlackIDs: []string{"U0123ABCD"}})
	})

	t.Run("Purging a person on issues", func(t *testing.T) {
		s, _ := newTestStore(t)
		mustRoster(t, s)
		alone := mustAdd(t, s, NewIssue{Title: "alone", Status: StatusWaiting, WaitingOn: []int64{sam}})
		shared := mustAdd(t, s, NewIssue{Title: "shared", Status: StatusWaiting, WaitingOn: []int64{sam, alex}})
		owed := mustAdd(t, s, NewIssue{Title: "owed", OwedTo: []int64{sam}})
		gone := mustAdd(t, s, NewIssue{Title: "gone", OwedTo: []int64{sam}})
		mustDelete(t, s, gone.ID)
		if err := s.DeletePerson(ctx, sam); err != nil {
			t.Fatal(err)
		}
		if err := s.PurgePerson(ctx, sam); err != nil {
			t.Fatal(err)
		}
		if got := mustGet(t, s, alone.ID); got.Status != StatusOpen || len(got.WaitingOn) != 0 {
			t.Errorf("alone is %s on %v, want open on no one", got.Status, refIDs(got.WaitingOn))
		}
		if got := mustGet(t, s, shared.ID); got.Status != StatusWaiting || !sameIDs(got.WaitingOn, alex) {
			t.Errorf("shared is %s on %v, want waiting on Alex Kim alone", got.Status, refIDs(got.WaitingOn))
		}
		// A deleted issue loses them too, so restoring it cannot bring back
		// someone purged.
		for _, is := range []Issue{owed, gone} {
			if got := mustGet(t, s, is.ID); len(got.OwedTo) != 0 {
				t.Errorf("%s is owed to %v, want no one", is.Title, refIDs(got.OwedTo))
			}
		}
	})

	t.Run("restoring", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		if err := s.DeletePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.RestorePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if got, _ := s.GetPerson(ctx, p.ID); !got.DeletedAt.IsZero() {
			t.Errorf("deleted at %v, want restored", got.DeletedAt)
		}
	})

	tests := []struct {
		name    string
		deleted bool
		run     func(s *Store, id int64) error
		wantErr error
	}{
		{"purging a live person", false, func(s *Store, id int64) error { return s.PurgePerson(ctx, id) }, errs.PersonNotDeleted},
		{"restoring a live person", false, func(s *Store, id int64) error { return s.RestorePerson(ctx, id) }, errs.PersonNotDeleted},
		{"deleting twice", true, func(s *Store, id int64) error { return s.DeletePerson(ctx, id) }, errs.PersonDeleted},
		{"updating a deleted person", true, func(s *Store, id int64) error {
			_, err := s.UpdatePerson(ctx, id, PersonPatch{Notes: ptr("late")})
			return err
		}, errs.PersonDeleted},
		{"missing person", false, func(s *Store, id int64) error { return s.DeletePerson(ctx, 99) }, errs.PersonNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, c := newTestStore(t)
			p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
			if tt.deleted {
				if err := s.DeletePerson(ctx, p.ID); err != nil {
					t.Fatal(err)
				}
			}
			before, _ := s.GetPerson(ctx, p.ID)
			c.advance(time.Minute)
			if err := tt.run(s, p.ID); !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if after, _ := s.GetPerson(ctx, p.ID); !reflect.DeepEqual(after, before) {
				t.Errorf("person changed:\n got %+v\nwant %+v", after, before)
			}
		})
	}
}

func TestDeletedPeople(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("hidden from the list", func(t *testing.T) {
		s, c := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee"})
		if err := s.DeletePerson(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		if page, _ := s.ListPeople(ctx, query.View{}); len(page.Items) != 0 {
			t.Errorf("default list = %v, want nobody", names(page.Items))
		}
		got, err := s.GetPerson(ctx, p.ID)
		if err != nil || !got.DeletedAt.Equal(c.t) {
			t.Errorf("GetPerson() deleted at %v, %v; want %v", got.DeletedAt, err, c.t)
		}
	})

	tests := []struct {
		name      string
		run       func(s *Store) error
		wantField string
	}{
		{"Identity held by a deleted person", func(s *Store) error {
			_, err := s.CreatePerson(ctx, NewPerson{Name: "Alex Kim", SlackIDs: []string{"U0123ABCD"}})
			return err
		}, "slack_id"},
		{"name held by a deleted person", func(s *Store) error {
			_, err := s.CreatePerson(ctx, NewPerson{Name: "sam lee"})
			return err
		}, "name"},
		{"renaming to a deleted person's name", func(s *Store) error {
			p := mustPerson(t, s, NewPerson{Name: "Alex Kim"})
			_, err := s.UpdatePerson(ctx, p.ID, PersonPatch{Name: ptr("Sam Lee")})
			return err
		}, "name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			p := mustPerson(t, s, NewPerson{Name: "Sam Lee", SlackIDs: []string{"U0123ABCD"}})
			if err := s.DeletePerson(ctx, p.ID); err != nil {
				t.Fatal(err)
			}
			err := tt.run(s)
			if !errors.Is(err, errs.PersonExists) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want person_exists naming %q", err, errs.FieldOf(err), tt.wantField)
			}
			if !strings.Contains(err.Error(), "deleted") {
				t.Errorf("message %q does not say the holder is deleted", err.Error())
			}
		})
	}
}

// TestPersonTextValues checks a person's values go through the text rules,
// which are tested once on their own.
func TestPersonTextValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	if _, err := s.CreatePerson(ctx, NewPerson{Name: "Sam\tLee"}); !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "name" {
		t.Errorf("tab in name: error = %v (field %q), want invalid naming name", err, errs.FieldOf(err))
	}
	p := mustPerson(t, s, NewPerson{Name: "Sam Lee", Notes: "Goals:\r\n\tship billing", PrivateNotes: "Lead role?\r\n\tsoon"})
	if p.Notes != "Goals:\n\tship billing" || p.PrivateNotes != "Lead role?\n\tsoon" {
		t.Errorf("notes = %q and %q, want \\n line breaks and the tabs kept", p.Notes, p.PrivateNotes)
	}
	if _, err := s.UpdatePerson(ctx, p.ID, PersonPatch{PrivateNotes: ptr("a\x1bb")}); !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != "private_notes" {
		t.Errorf("escape in private notes: error = %v (field %q), want invalid naming private_notes", err, errs.FieldOf(err))
	}
}

func TestPrivateNotes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("both kinds of notes", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee", Notes: "Owns the billing service", PrivateNotes: "Ready for a lead role"})
		got, err := s.GetPerson(ctx, p.ID)
		if err != nil || got.Notes != "Owns the billing service" || got.PrivateNotes != "Ready for a lead role" {
			t.Errorf("GetPerson() = %+v, %v; want each kind of notes in its field", got, err)
		}
	})

	t.Run("clearing private notes", func(t *testing.T) {
		s, _ := newTestStore(t)
		p := mustPerson(t, s, NewPerson{Name: "Sam Lee", Notes: "Owns the billing service", PrivateNotes: "Ready for a lead role"})
		got, err := s.UpdatePerson(ctx, p.ID, PersonPatch{PrivateNotes: ptr("")})
		if err != nil || got.PrivateNotes != "" || got.Notes != "Owns the billing service" {
			t.Errorf("UpdatePerson() = %+v, %v; want no private notes and the notes kept", got, err)
		}
	})
}
