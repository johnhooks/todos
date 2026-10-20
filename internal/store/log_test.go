package store

import (
	"bytes"
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/query"
)

// newLoggedStore returns a store logging at level into the returned buffer.
func newLoggedStore(t *testing.T, level slog.Level) (*Store, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	ctx := logging.ContextWithLogger(context.Background(), logging.New(&buf, level))
	s, err := Open(ctx, filepath.Join(t.TempDir(), "todos.db"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { s.Close() })
	buf.Reset()
	return s, &buf
}

func logLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, s := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if s == "" {
			continue
		}
		var line map[string]any
		if err := jsonv2.Unmarshal([]byte(s), &line); err != nil {
			t.Fatalf("log line is not JSON: %q", s)
		}
		out = append(out, line)
	}
	return out
}

func TestOpenLogs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "todos.db")
	v2 := fstest.MapFS{}
	for _, name := range []string{"0001_initial.sql", "0002_soft_delete.sql"} {
		body, err := os.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		v2[name] = &fstest.MapFile{Data: body}
	}
	old, err := open(logging.ContextWithLogger(ctx, slog.New(slog.DiscardHandler)), path, v2)
	if err != nil {
		t.Fatal(err)
	}
	old.Close()

	var buf bytes.Buffer
	s, err := Open(logging.ContextWithLogger(ctx, logging.New(&buf, slog.LevelInfo)), path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	lines := logLines(t, &buf)
	wantUpgrades := latestVersion(t) - 2
	if len(lines) != wantUpgrades+1 {
		t.Fatalf("got %d lines, want %d upgrades then open: %v", len(lines), wantUpgrades, lines)
	}
	for i, up := range lines[:wantUpgrades] {
		if up["msg"] != "upgrade" || up["from"] != float64(2+i) || up["to"] != float64(3+i) {
			t.Errorf("upgrade entry = %v, want from %d to %d", up, 2+i, 3+i)
		}
	}
	opened := lines[wantUpgrades]
	if opened["msg"] != "open" || opened["path"] != path || opened["level"] != "INFO" {
		t.Errorf("open entry = %v, want path %s", opened, path)
	}
}

func TestWriteLogs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name    string
		write   func(s *Store, id int64) error
		wantErr error
		want    map[string]any
	}{
		{
			name: "successful write",
			write: func(s *Store, id int64) error {
				_, err := s.UpdateIssue(ctx, id, IssuePatch{Status: ptr(StatusDone)})
				return err
			},
			want: map[string]any{"level": "INFO", "msg": "write", "op": "update_issue", "issue": float64(1), "outcome": "changed"},
		},
		{
			name: "unchanged write",
			write: func(s *Store, id int64) error {
				_, err := s.UpdateIssue(ctx, id, IssuePatch{Status: ptr(StatusOpen)})
				return err
			},
			want: map[string]any{"level": "INFO", "op": "update_issue", "issue": float64(1), "outcome": "unchanged"},
		},
		{
			name: "rejected write",
			write: func(s *Store, id int64) error {
				if err := s.DeleteIssue(ctx, id); err != nil {
					return err
				}
				_, err := s.UpdateIssue(ctx, id, IssuePatch{Status: ptr(StatusDone)})
				return err
			},
			wantErr: errs.IssueDeleted,
			want:    map[string]any{"level": "INFO", "op": "update_issue", "issue": float64(1), "outcome": "issue_deleted"},
		},
		{
			name: "invalid write names the field",
			write: func(s *Store, id int64) error {
				_, err := s.UpdateIssue(ctx, id, IssuePatch{Title: ptr("")})
				return err
			},
			wantErr: errs.Invalid,
			want:    map[string]any{"level": "INFO", "op": "update_issue", "outcome": "invalid", "field": "title"},
		},
		{
			name: "create logs the new id",
			write: func(s *Store, id int64) error {
				_, err := s.AddIssue(ctx, NewIssue{Title: "Second"})
				return err
			},
			want: map[string]any{"level": "INFO", "op": "add_issue", "issue": float64(2), "outcome": "changed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, buf := newLoggedStore(t, slog.LevelInfo)
			is := mustAdd(t, s, NewIssue{Title: "First"})
			buf.Reset()

			if err := tt.write(s, is.ID); !errors.Is(err, tt.wantErr) {
				t.Fatalf("write error = %v, want %v", err, tt.wantErr)
			}
			lines := logLines(t, buf)
			last := lines[len(lines)-1]
			for k, v := range tt.want {
				if last[k] != v {
					t.Errorf("%s = %v, want %v (line %v)", k, last[k], v, last)
				}
			}
			if _, ok := last["duration_ms"].(float64); !ok {
				t.Errorf("no duration_ms in %v", last)
			}
		})
	}
}

func TestInternalFailureLogsOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, buf := newLoggedStore(t, slog.LevelDebug)
	is := mustAdd(t, s, NewIssue{Title: "First"})
	if _, err := s.db.Exec(`CREATE TRIGGER fail BEFORE UPDATE ON issues BEGIN SELECT RAISE(ABORT, 'disk gone'); END`); err != nil {
		t.Fatal(err)
	}
	buf.Reset()

	if _, err := s.UpdateIssue(ctx, is.ID, IssuePatch{Status: ptr(StatusDone)}); !errors.Is(err, errs.Internal) {
		t.Fatalf("UpdateIssue() error = %v, want internal", err)
	}
	var errLines []map[string]any
	for _, l := range logLines(t, buf) {
		if l["level"] == "ERROR" {
			errLines = append(errLines, l)
		}
	}
	if len(errLines) != 1 {
		t.Fatalf("got %d error lines, want 1: %v", len(errLines), errLines)
	}
	l := errLines[0]
	cause, _ := l["err"].(map[string]any)["cause"].(string)
	if l["op"] != "update_issue" || l["outcome"] != "internal" || !strings.Contains(cause, "disk gone") {
		t.Errorf("error line = %v, want update_issue, internal and the cause", l)
	}
}

func TestReadLogs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name  string
		level slog.Level
		read  func(s *Store, id int64) error
		want  []map[string]any
	}{
		{
			name:  "debug enabled",
			level: slog.LevelDebug,
			read: func(s *Store, id int64) error {
				_, err := s.ListIssues(ctx, query.View{})
				return err
			},
			want: []map[string]any{{"level": "DEBUG", "msg": "read", "op": "list_issues", "outcome": "ok"}},
		},
		{
			name:  "rejected project view",
			level: slog.LevelDebug,
			read: func(s *Store, id int64) error {
				if _, err := s.ListProjects(ctx, query.View{Filters: []query.Filter{query.Is("priority", "high")}}); !errors.Is(err, errs.Invalid) {
					return errors.New("want invalid")
				}
				return nil
			},
			want: []map[string]any{{"level": "DEBUG", "op": "list_projects", "outcome": "invalid"}},
		},
		{
			name:  "issue detail logs once",
			level: slog.LevelDebug,
			read: func(s *Store, id int64) error {
				_, err := s.GetIssue(ctx, id)
				return err
			},
			want: []map[string]any{{"op": "get_issue", "issue": float64(1), "outcome": "ok"}},
		},
		{
			name:  "not found is debug",
			level: slog.LevelDebug,
			read: func(s *Store, id int64) error {
				if _, err := s.GetIssue(ctx, 99); !errors.Is(err, errs.IssueNotFound) {
					return err
				}
				return nil
			},
			want: []map[string]any{{"level": "DEBUG", "op": "get_issue", "issue": float64(99), "outcome": "issue_not_found"}},
		},
		{
			name:  "info writes nothing",
			level: slog.LevelInfo,
			read: func(s *Store, id int64) error {
				_, err := s.GetIssue(ctx, id)
				return err
			},
		},
		{
			name:  "internal failure is an error",
			level: slog.LevelInfo,
			read: func(s *Store, id int64) error {
				if _, err := s.db.Exec(`DROP TABLE issue_labels`); err != nil {
					return err
				}
				if _, err := s.ListLabels(ctx); !errors.Is(err, errs.Internal) {
					return errors.New("want internal")
				}
				return nil
			},
			want: []map[string]any{{"level": "ERROR", "op": "list_labels", "outcome": "internal"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, buf := newLoggedStore(t, tt.level)
			is := mustAdd(t, s, NewIssue{Title: "First"})
			buf.Reset()

			if err := tt.read(s, is.ID); err != nil {
				t.Fatal(err)
			}
			lines := logLines(t, buf)
			if len(lines) != len(tt.want) {
				t.Fatalf("got %d lines, want %d: %v", len(lines), len(tt.want), lines)
			}
			for i, want := range tt.want {
				for k, v := range want {
					if lines[i][k] != v {
						t.Errorf("line %d %s = %v, want %v (line %v)", i, k, lines[i][k], v, lines[i])
					}
				}
			}
		})
	}
}

// TestNoContentInLog runs every write and read with distinctive values, some
// rejected so their messages would quote them, and finds none in the log.
func TestNoContentInLog(t *testing.T) {
	t.Parallel()
	s, buf := newLoggedStore(t, slog.LevelDebug)
	ctx := WithReason(WithVia(context.Background(), "via-zebra"), "reason-zebra")
	content := []string{
		"title-zebra", "notes-zebra", "waiting-zebra", "owed-zebra", "source-zebra",
		"comment-zebra", "label-zebra", "acme/zebra#12", "project-zebra", "description-zebra",
		"via-zebra", "reason-zebra", "renamed-zebra", "label-other-zebra",
		"kind-zebra", "link-zebra",
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	reject := func(err error) {
		t.Helper()
		if err == nil {
			t.Fatal("write succeeded, want it rejected")
		}
	}

	p, err := s.CreateProject(ctx, NewProject{Name: "project-zebra", Description: "description-zebra"})
	must(err)
	_, err = s.CreateProject(ctx, NewProject{Name: "project-zebra"})
	reject(err)
	_, err = s.UpdateProject(ctx, p.ID, ProjectPatch{Name: ptr("renamed-zebra")})
	must(err)
	is, err := s.AddIssue(ctx, NewIssue{
		Title: "title-zebra", Notes: "notes-zebra", Status: StatusWaiting, WaitingOn: "waiting-zebra",
		OwedTo: "owed-zebra", Source: "source-zebra", ProjectID: &p.ID, Priority: PriorityHigh,
	})
	must(err)
	_, err = s.AddIssue(ctx, NewIssue{Title: "title-zebra\nsecond line"})
	reject(err)
	_, err = s.UpdateIssue(ctx, is.ID, IssuePatch{Notes: ptr("notes-zebra again"), OwedTo: ptr("owed-zebra 2")})
	must(err)
	c, err := s.AddComment(ctx, is.ID, "comment-zebra")
	must(err)
	must(s.AddLabel(ctx, is.ID, "label-zebra"))
	must(s.AddLabel(ctx, is.ID, "label-other-zebra"))
	must(s.RemoveLabel(ctx, is.ID, "label-other-zebra"))
	l, err := s.AddLink(ctx, is.ID, "https://github.com/acme/zebra/pull/12")
	must(err)
	_, err = s.AddLink(ctx, is.ID, "https://github.com/acme/zebra/pull/12")
	reject(err)
	_, err = s.AddLink(ctx, is.ID, "link-zebra")
	reject(err)
	_, err = s.AddIssue(ctx, NewIssue{Title: "x", Links: []string{"link-zebra"}})
	reject(err)
	other, err := s.AddIssue(ctx, NewIssue{Title: "title-zebra"})
	must(err)
	must(s.AddRelation(ctx, is.ID, RelationBlocks, other.ID))
	reject(s.AddRelation(ctx, other.ID, RelationRelated, is.ID))
	reject(s.AddRelation(ctx, other.ID, "kind-zebra", is.ID))
	must(s.RemoveRelation(ctx, other.ID, is.ID))
	must(s.AddRelation(ctx, other.ID, RelationDuplicateOf, is.ID))

	_, err = s.GetIssue(ctx, is.ID)
	must(err)
	_, err = s.ListIssues(ctx, query.View{Search: "title-zebra", Filters: []query.Filter{query.Is("person", "owed-zebra"), query.IsAny("labels", []string{"label-zebra"})}})
	must(err)
	_, err = s.GetProject(ctx, p.ID)
	must(err)
	_, err = s.ListProjects(ctx, query.View{Search: "project-zebra"})
	must(err)
	_, err = s.ListLabels(ctx)
	must(err)
	_, err = s.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", is.ID)}})
	must(err)
	// A rejected view's message quotes what was wrong; only its code and
	// field may reach the log.
	_, err = s.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("field-zebra", "x")}})
	reject(err)
	_, err = s.ListIssues(ctx, query.View{Filters: []query.Filter{query.Is("priority", "priority-zebra")}})
	reject(err)

	_, err = s.RemoveLink(ctx, is.ID, l.Ref)
	must(err)
	_, err = s.DeleteComment(ctx, c.ID)
	must(err)
	_, err = s.RestoreComment(ctx, c.ID)
	must(err)
	must(s.DeleteIssue(ctx, is.ID))
	_, err = s.UpdateIssue(ctx, is.ID, IssuePatch{Title: ptr("title-zebra")})
	reject(err)
	must(s.RestoreIssue(ctx, is.ID))
	_, err = s.DeleteComment(ctx, c.ID)
	must(err)
	must(s.PurgeComment(ctx, c.ID))
	must(s.DeleteProject(ctx, p.ID))
	_, err = s.ListProjects(ctx, query.View{Filters: []query.Filter{query.Is("deleted", true)}})
	must(err)
	must(s.RestoreProject(ctx, p.ID))
	must(s.DeleteIssue(ctx, is.ID))
	must(s.PurgeIssue(ctx, is.ID))
	must(s.DeleteProject(ctx, p.ID))
	must(s.PurgeProject(ctx, p.ID))

	out := buf.String()
	if n := strings.Count(out, "\n"); n < 30 {
		t.Fatalf("only %d log lines; the operations above were not all logged", n)
	}
	for _, v := range content {
		if strings.Contains(out, v) {
			t.Errorf("log contains %q", v)
		}
	}
	if strings.Contains(out, "zebra") {
		t.Errorf("log contains a stored value:\n%s", out)
	}
}
