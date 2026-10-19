package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"todos/internal/errs"
	"todos/internal/query"
)

func TestSingleLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      string
		want    string
		wantMsg string
	}{
		{name: "trimmed", in: "  Reply on ABC-123 ", want: "Reply on ABC-123"},
		{name: "emoji with a joiner", in: "Pair 👩\u200d💻", want: "Pair 👩\u200d💻"},
		{name: "visible text beside a zero-width space", in: "a\u200bb", want: "a\u200bb"},
		{name: "error on ESC", in: "a\x1b[2Kb", wantMsg: "Title cannot hold control or text direction characters."},
		{name: "error on tab", in: "a\tb", wantMsg: "Title cannot hold control or text direction characters."},
		{name: "error on DEL", in: "a\x7fb", wantMsg: "Title cannot hold control or text direction characters."},
		{name: "error on next line", in: "a\u0085b", wantMsg: "Title cannot hold control or text direction characters."},
		{name: "error on line break", in: "a\nb", wantMsg: "Title must be one line."},
		{name: "error on line separator", in: "a\u2028b", wantMsg: "Title must be one line."},
		{name: "error on right-to-left override", in: "a\u202eb", wantMsg: "Title cannot hold control or text direction characters."},
		{name: "error on isolate", in: "a\u2066b", wantMsg: "Title cannot hold control or text direction characters."},
		{name: "error on zero-width space alone", in: "\u200b\u200b", wantMsg: "Title is required."},
		{name: "error on byte order mark alone", in: " \ufeff ", wantMsg: "Title is required."},
		{name: "error on invalid UTF-8", in: "a\xff\xfeb", wantMsg: "Title must be valid UTF-8."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := singleLine("title", "Title", tt.in, true)
			if tt.wantMsg == "" {
				if err != nil || got != tt.want {
					t.Errorf("singleLine(%q) = %q, %v; want %q", tt.in, got, err, tt.want)
				}
				return
			}
			if !errors.Is(err, errs.Invalid) || err.Error() != tt.wantMsg || errs.FieldOf(err) != "title" {
				t.Errorf("singleLine(%q) error = %v (field %q), want %q", tt.in, err, errs.FieldOf(err), tt.wantMsg)
			}
		})
	}
}

func TestMultiLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{name: "tabs and line breaks kept", in: "a\tb\r\nc\nd", want: "a\tb\nc\nd"},
		{name: "not trimmed", in: "  indented\n", want: "  indented\n"},
		{name: "error on ESC", in: "a\x1b]0;title\x07", wantErr: errs.Invalid},
		{name: "error on a lone carriage return", in: "a\rb", wantErr: errs.Invalid},
		{name: "error on isolate", in: "a\u2067b", wantErr: errs.Invalid},
		{name: "error on invalid UTF-8", in: "\xff", wantErr: errs.Invalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := multiLine("notes", "Notes", tt.in, false)
			if !errors.Is(err, tt.wantErr) || (err == nil && got != tt.want) {
				t.Errorf("multiLine(%q) = %q, %v; want %q, %v", tt.in, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestTextValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name      string
		run       func(t *testing.T, s *Store) error
		wantField string
		wantMsg   string
	}{
		{name: "invalid UTF-8", run: func(t *testing.T, s *Store) error {
			_, err := s.AddIssue(ctx, NewIssue{Title: "a\xff\xfe"})
			return err
		}, wantField: "title"},
		{name: "escape sequence in a title", run: func(t *testing.T, s *Store) error {
			_, err := s.AddIssue(ctx, NewIssue{Title: "a\x1b[2K"})
			return err
		}, wantField: "title"},
		{name: "tab in a single-line value", run: func(t *testing.T, s *Store) error {
			_, err := s.AddIssue(ctx, NewIssue{Title: "x", OwedTo: "Sam\tKim"})
			return err
		}, wantField: "owed_to"},
		{name: "source on one line", run: func(t *testing.T, s *Store) error {
			_, err := s.AddIssue(ctx, NewIssue{Title: "x", Source: "acme/repo\nmore"})
			return err
		}, wantField: "source"},
		{name: "source trimmed", run: func(t *testing.T, s *Store) error {
			is, err := s.AddIssue(ctx, NewIssue{Title: "x", Source: "  acme/repo "})
			if err == nil && is.Source != "acme/repo" {
				t.Errorf("source = %q", is.Source)
			}
			return err
		}},
		{name: "right-to-left override", run: func(t *testing.T, s *Store) error {
			_, err := s.CreateProject(ctx, NewProject{Name: "Billing\u202e"})
			return err
		}, wantField: "name"},
		{name: "tabs and line breaks in notes", run: func(t *testing.T, s *Store) error {
			is, err := s.AddIssue(ctx, NewIssue{Title: "x", Notes: "a\tb\r\nc"})
			if err == nil && is.Notes != "a\tb\nc" {
				t.Errorf("notes = %q", is.Notes)
			}
			return err
		}},
		{name: "escape sequence in a comment", run: func(t *testing.T, s *Store) error {
			is := mustAdd(t, s, NewIssue{Title: "x"})
			_, err := s.AddComment(ctx, is.ID, "see \x1b[31mred")
			return err
		}, wantField: "body"},
		{name: "invisible comment", run: func(t *testing.T, s *Store) error {
			is := mustAdd(t, s, NewIssue{Title: "x"})
			_, err := s.AddComment(ctx, is.ID, "\u200b\n")
			return err
		}, wantField: "body", wantMsg: "A comment cannot be empty."},
		{name: "only invisible characters", run: func(t *testing.T, s *Store) error {
			_, err := s.AddIssue(ctx, NewIssue{Title: "\u200b"})
			return err
		}, wantField: "title", wantMsg: "Title is required."},
		{name: "label", run: func(t *testing.T, s *Store) error {
			is := mustAdd(t, s, NewIssue{Title: "x"})
			return s.AddLabel(ctx, is.ID, "re\x1bview")
		}, wantField: "name"},
		{name: "reason", run: func(t *testing.T, s *Store) error {
			_, err := s.AddIssue(WithReason(ctx, "because\u202e"), NewIssue{Title: "x"})
			return err
		}, wantField: "reason"},
		{name: "project description", run: func(t *testing.T, s *Store) error {
			_, err := s.CreateProject(ctx, NewProject{Name: "Billing", Description: "a\x1bb"})
			return err
		}, wantField: "description"},
		{name: "edited notes are checked", run: func(t *testing.T, s *Store) error {
			is := mustAdd(t, s, NewIssue{Title: "x"})
			_, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Notes: ptr("a\x07")})
			return err
		}, wantField: "notes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestStore(t)
			err := tt.run(t, s)
			if tt.wantField == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != tt.wantField {
				t.Fatalf("error = %v (field %q), want invalid naming %q", err, errs.FieldOf(err), tt.wantField)
			}
			if tt.wantMsg != "" && err.Error() != tt.wantMsg {
				t.Errorf("message = %q, want %q", err.Error(), tt.wantMsg)
			}
			if msg := err.Error(); strings.ContainsAny(msg, "\x1b\u202e") || !utf8.ValidString(msg) {
				t.Errorf("message %q echoes the value", err.Error())
			}
		})
	}
}

func TestStoredValueCarriedOver(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	is := mustAdd(t, s, NewIssue{Title: "x"})
	p := mustProject(t, s, "Billing")
	title, name := "a\x1b[2Kb\tc", "Bill\u202eing"
	if _, err := s.db.ExecContext(ctx, `UPDATE issues SET title = ?, notes = ? WHERE id = ?`, title, "n\x07", is.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE projects SET name = ?, description = ? WHERE id = ?`, name, "d\x07", p.ID); err != nil {
		t.Fatal(err)
	}

	got, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Status: ptr(StatusDone)})
	if err != nil {
		t.Fatalf("marking done: %v", err)
	}
	if got.Status != StatusDone || got.Title != title {
		t.Errorf("issue = %s %q, want done with the title unchanged", got.Status, got.Title)
	}
	gp, err := s.UpdateProject(ctx, p.ID, ProjectPatch{Status: ptr(ProjectDone)})
	if err != nil {
		t.Fatalf("closing project: %v", err)
	}
	if gp.Name != name {
		t.Errorf("project name = %q, want it unchanged", gp.Name)
	}
	// A new value is still checked.
	if _, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Title: ptr("b\x1b")}); !errors.Is(err, errs.Invalid) {
		t.Errorf("new title error = %v, want invalid", err)
	}
}

// TestStoredInvalidUTF8Replaced checks that a title stored before text was
// checked can be replaced, its old value kept in history with U+FFFD.
func TestStoredInvalidUTF8Replaced(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newTestStore(t)
	is := mustAdd(t, s, NewIssue{Title: "x"})
	if _, err := s.db.ExecContext(ctx, `UPDATE issues SET title = ? WHERE id = ?`, "a\xffb", is.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Title: ptr("fixed")}); err != nil {
		t.Fatalf("replacing the title: %v", err)
	}
	page, err := s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}, Sort: &query.Sort{Field: "at", Direction: query.Desc}})
	if err != nil {
		t.Fatal(err)
	}
	if got := page.Items[0].Changes[0].Fields["title"]; got != (FieldDiff{Old: "a�b", New: "fixed"}) {
		t.Errorf("title change = %+v", got)
	}
}
