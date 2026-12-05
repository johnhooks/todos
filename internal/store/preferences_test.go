package store

import (
	"strings"
	"testing"

	"todos/internal/errs"
	"todos/internal/query"
)

func TestPreferences(t *testing.T) {
	t.Parallel()
	s, _ := newTestStore(t)
	ctx := quiet()
	history := func() int {
		t.Helper()
		page, err := s.History(ctx, query.View{PerPage: query.EveryMatch})
		if err != nil {
			t.Fatal(err)
		}
		return len(page.Items)
	}
	before := history()

	t.Run("Written and read", func(t *testing.T) {
		if err := s.SetPreference(ctx, "view:/backlog", "priority=high"); err != nil {
			t.Fatal(err)
		}
		if v, ok, err := s.Preference(ctx, "view:/backlog"); err != nil || !ok || v != "priority=high" {
			t.Errorf("read %q %v %v", v, ok, err)
		}
		if n := history(); n != before {
			t.Errorf("history has %d entries, want %d", n, before)
		}
		if n := count(t, s, `SELECT COUNT(*) FROM changesets`); n != 0 {
			t.Errorf("%d changesets after a preference write", n)
		}
	})

	t.Run("Removed by an empty value", func(t *testing.T) {
		if err := s.SetPreference(ctx, "view:/someday", "order=due"); err != nil {
			t.Fatal(err)
		}
		if err := s.SetPreference(ctx, "view:/someday", ""); err != nil {
			t.Fatal(err)
		}
		if v, ok, err := s.Preference(ctx, "view:/someday"); err != nil || ok || v != "" {
			t.Errorf("read %q %v %v", v, ok, err)
		}
	})

	t.Run("Too long", func(t *testing.T) {
		if err := s.SetPreference(ctx, "view:/issues", "q=kept"); err != nil {
			t.Fatal(err)
		}
		for _, tt := range []struct{ key, value, field string }{
			{"view:/issues", strings.Repeat("x", 4001), "value"},
			{strings.Repeat("k", 201), "v", "key"},
			{"", "v", "key"},
		} {
			err := s.SetPreference(ctx, tt.key, tt.value)
			if errs.CodeOf(err) != errs.Invalid || errs.FieldOf(err) != tt.field {
				t.Errorf("%d-character key, %d-character value: %v", len(tt.key), len(tt.value), err)
			}
		}
		if v, _, _ := s.Preference(ctx, "view:/issues"); v != "q=kept" {
			t.Errorf("the key's value became %q", v)
		}
		if err := s.SetPreference(ctx, "view:/issues", strings.Repeat("é", 4000)); err != nil {
			t.Errorf("4000 characters refused: %v", err)
		}
	})
}
