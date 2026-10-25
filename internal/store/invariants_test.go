package store

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

// TestInvariantsUnderRandomWrites runs random sequences of every write, valid
// or not, and checks the rules the store relies on but no single write
// enforces. Purge and GetIssue assume nothing live sits under a deleted issue;
// that holds only because every write path refuses to create it.
func TestInvariantsUnderRandomWrites(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceEnabled {
		t.Skip("runs 2,400 random writes")
	}
	for seed := uint64(1); seed <= 8; seed++ {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			t.Parallel()
			s, c := newTestStore(t)
			r := rand.New(rand.NewPCG(seed, seed))
			var log []string
			const steps = 300
			for step := range steps {
				before, loopsBefore := changesetSeq(t, s), blockingLoops(t, s)
				name, err := randomWrite(t, s, r)
				log = append(log, fmt.Sprintf("%d %s: %v", step, name, err))
				var e *errs.Error
				if err != nil && (!errors.As(err, &e) || !e.Safe) {
					t.Fatalf("unsafe error from %s: %v\n%s", name, err, tail(log))
				}
				// A write that changed nothing also leaves none, so success allows 0 or 1.
				added := changesetSeq(t, s) - before
				if (err != nil && added != 0) || added > 1 {
					t.Fatalf("%s (error %v) added %d changesets\n%s", name, err, added, tail(log))
				}
				// Restoring an issue may close a loop, which is accepted; adding a
				// relation never may.
				if strings.HasPrefix(name, "AddRelation") && blockingLoops(t, s) > loopsBefore {
					t.Fatalf("%s closed a blocking loop\n%s", name, tail(log))
				}
				// The read-through checks are slow under -race, so they run every 25 steps.
				full := step%25 == 24 || step == steps-1
				if msg := checkInvariants(t, s, full); msg != "" {
					t.Fatalf("after %s: %s\n%s", name, msg, tail(log))
				}
				// Same-second writes are the case deleted_with exists for.
				if r.IntN(3) == 0 {
					c.advance(time.Second)
				}
			}
		})
	}
}

// changesetSeq is the last changeset id ever given; a rolled-back write
// leaves it unchanged.
func changesetSeq(t *testing.T, s *Store) int {
	t.Helper()
	return count(t, s, `SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'changesets'), 0)`)
}

func tail(log []string) string {
	if len(log) > 20 {
		log = log[len(log)-20:]
	}
	out := ""
	for _, l := range log {
		out += "  " + l + "\n"
	}
	return out
}

// queryIDs runs a query returning one id column; a failed read fails the
// test rather than quietly returning fewer ids.
func queryIDs(t *testing.T, s *Store, query string, args ...any) []int64 {
	t.Helper()
	rows, err := s.db.Query(query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// pick returns a stored id from table, or now and then one that does not exist.
func pick(t *testing.T, s *Store, r *rand.Rand, table string) int64 {
	t.Helper()
	var max int64
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM ` + table).Scan(&max); err != nil {
		t.Fatal(err)
	}
	return r.Int64N(max + 2) // 0 and max+1 never exist
}

// pickWhere usually returns an issue matching cond, so deletes and restores
// reach nested states instead of mostly failing on a random id.
// Ids are chosen from r, not SQL random(), so a seed replays exactly.
func pickWhere(t *testing.T, s *Store, r *rand.Rand, fallback int64, cond string) int64 {
	t.Helper()
	if r.IntN(5) == 0 {
		return fallback
	}
	found := queryIDs(t, s, `SELECT id FROM issues WHERE `+cond+` ORDER BY id`)
	if len(found) == 0 {
		return fallback
	}
	return found[r.IntN(len(found))]
}

func randomWrite(t *testing.T, s *Store, r *rand.Rand) (string, error) {
	ctx := context.Background()
	issue, project, comment := pick(t, s, r, "issues"), pick(t, s, r, "projects"), pick(t, s, r, "comments")
	person := pick(t, s, r, "people")
	labels := []string{"review", "ops"}

	switch r.IntN(23) {
	case 0, 1, 2:
		in := NewIssue{Title: "x"}
		if r.IntN(2) == 0 {
			in.ParentID = issue
		}
		if r.IntN(3) == 0 {
			in.ProjectID = &project
		}
		if r.IntN(4) == 0 {
			in.Today = true
		}
		if r.IntN(6) == 0 {
			in.Status = StatusDoing
		}
		_, err := s.AddIssue(ctx, in)
		return fmt.Sprintf("AddIssue(parent %d)", in.ParentID), err
	case 3:
		p, what := IssuePatch{}, ""
		switch r.IntN(7) {
		case 0:
			p.ParentID = ptr(pick(t, s, r, "issues"))
			what = fmt.Sprintf("parent %d", *p.ParentID)
		case 1:
			p.ProjectID, what = &project, fmt.Sprintf("project %d", project)
		case 2:
			p.Status, what = ptr(StatusDone), "done"
		case 3:
			p.Today, what = ptr(r.IntN(3) != 0), "today"
		case 4:
			p.SnoozedUntil, what = ptr("2026-10-30"), "snoozed"
		case 5:
			p.Status, what = ptr(StatusDoing), "doing"
		default:
			p.Status, p.WaitingOn, what = ptr(StatusWaiting), &[]int64{person}, fmt.Sprintf("waiting on %d", person)
			if r.IntN(2) == 0 {
				p.OwedTo = &[]int64{person}
			}
		}
		_, err := s.UpdateIssue(ctx, issue, p)
		return fmt.Sprintf("UpdateIssue(%d, %s)", issue, what), err
	case 4, 5:
		id := pickWhere(t, s, r, issue, `deleted_at IS NULL`)
		return fmt.Sprintf("DeleteIssue(%d)", id), s.DeleteIssue(ctx, id)
	case 6:
		id := pickWhere(t, s, r, issue, `deleted_at IS NOT NULL
			AND (parent_id IS NULL OR parent_id IN (SELECT id FROM issues WHERE deleted_at IS NULL))`)
		return fmt.Sprintf("RestoreIssue(%d)", id), s.RestoreIssue(ctx, id)
	case 7:
		return fmt.Sprintf("PurgeIssue(%d)", issue), s.PurgeIssue(ctx, issue)
	case 8:
		_, err := s.AddComment(ctx, issue, "note")
		return fmt.Sprintf("AddComment(%d)", issue), err
	case 9:
		_, err := s.DeleteComment(ctx, comment)
		return fmt.Sprintf("DeleteComment(%d)", comment), err
	case 10:
		_, err := s.RestoreComment(ctx, comment)
		return fmt.Sprintf("RestoreComment(%d)", comment), err
	case 11:
		return fmt.Sprintf("PurgeComment(%d)", comment), s.PurgeComment(ctx, comment)
	case 12:
		l := labels[r.IntN(2)]
		if r.IntN(2) == 0 {
			return fmt.Sprintf("AddLabel(%d, %s)", issue, l), s.AddLabel(ctx, issue, l)
		}
		return fmt.Sprintf("RemoveLabel(%d, %s)", issue, l), s.RemoveLabel(ctx, issue, l)
	case 13:
		if r.IntN(2) == 0 {
			_, err := s.AddLink(ctx, issue, fmt.Sprintf("https://github.com/acme/repo/pull/%d", r.IntN(3)+1))
			return fmt.Sprintf("AddLink(%d)", issue), err
		}
		ref := fmt.Sprintf("acme/repo#%d", r.IntN(3)+1)
		_, err := s.RemoveLink(ctx, issue, ref)
		return fmt.Sprintf("RemoveLink(%d, %s)", issue, ref), err
	case 14:
		_, err := s.CreateProject(ctx, NewProject{Name: fmt.Sprintf("p%d", r.IntN(4))})
		return "CreateProject", err
	case 15:
		return fmt.Sprintf("DeleteProject(%d)", project), s.DeleteProject(ctx, project)
	case 16:
		return fmt.Sprintf("RestoreProject(%d)", project), s.RestoreProject(ctx, project)
	case 17, 18:
		a := pickWhere(t, s, r, issue, `deleted_at IS NULL`)
		b := pickWhere(t, s, r, pick(t, s, r, "issues"), `deleted_at IS NULL`)
		if r.IntN(4) == 0 {
			return fmt.Sprintf("RemoveRelation(%d, %d)", a, b), s.RemoveRelation(ctx, a, b)
		}
		kind := []RelationKind{RelationBlocks, RelationBlocks, RelationBlockedBy, RelationRelated, RelationDuplicateOf}[r.IntN(5)]
		return fmt.Sprintf("AddRelation(%d, %s, %d)", a, kind, b), s.AddRelation(ctx, a, kind, b)
	case 19:
		_, err := s.CreatePerson(ctx, NewPerson{Name: fmt.Sprintf("person %d", r.IntN(4))})
		return "CreatePerson", err
	case 20:
		if r.IntN(3) == 0 {
			return fmt.Sprintf("RestorePerson(%d)", person), s.RestorePerson(ctx, person)
		}
		return fmt.Sprintf("DeletePerson(%d)", person), s.DeletePerson(ctx, person)
	case 21:
		return fmt.Sprintf("PurgePerson(%d)", person), s.PurgePerson(ctx, person)
	default:
		return fmt.Sprintf("PurgeProject(%d)", project), s.PurgeProject(ctx, project)
	}
}

// blockingLoops counts the live issues that block themselves through a chain.
func blockingLoops(t *testing.T, s *Store) int {
	t.Helper()
	return count(t, s, `WITH RECURSIVE live AS (
			SELECT r.issue_id, r.related_id FROM issue_relations r
			JOIN issues a ON a.id = r.issue_id JOIN issues b ON b.id = r.related_id
			WHERE r.kind = 'blocks' AND a.deleted_at IS NULL AND b.deleted_at IS NULL
		), walk(start, id) AS (
			SELECT issue_id, related_id FROM live
			UNION
			SELECT w.start, l.related_id FROM walk w JOIN live l ON l.issue_id = w.id
		)
		SELECT COUNT(*) FROM walk WHERE id = start`)
}

// checkInvariants returns a description of the first broken rule, or "".
// full adds the integrity check and the checks through the public reads.
func checkInvariants(t *testing.T, s *Store, full bool) string {
	t.Helper()
	ctx := context.Background()
	zero := map[string]string{
		"changeset without changes": `SELECT COUNT(*) FROM changesets s
			WHERE NOT EXISTS (SELECT 1 FROM changes c WHERE c.changeset_id = s.id)`,
		"change naming a missing record": `SELECT COUNT(*) FROM changes c WHERE
			(c.issue_id IS NOT NULL AND c.issue_id NOT IN (SELECT id FROM issues)) OR
			(c.comment_id IS NOT NULL AND c.comment_id NOT IN (SELECT id FROM comments)) OR
			(c.project_id IS NOT NULL AND c.project_id NOT IN (SELECT id FROM projects)) OR
			(c.person_id IS NOT NULL AND c.person_id NOT IN (SELECT id FROM people)) OR
			(c.related_id IS NOT NULL AND c.related_id NOT IN (SELECT id FROM issues))`,
		"relation with a missing end": `SELECT COUNT(*) FROM issue_relations
			WHERE issue_id NOT IN (SELECT id FROM issues) OR related_id NOT IN (SELECT id FROM issues)`,
		"two relations between one pair": `SELECT COUNT(*) FROM (SELECT 1 FROM issue_relations
			GROUP BY MIN(issue_id, related_id), MAX(issue_id, related_id) HAVING COUNT(*) > 1)`,
		"waiting issue waiting on no one": `SELECT COUNT(*) FROM issues i WHERE i.status = 'waiting'
			AND NOT EXISTS (SELECT 1 FROM issue_people ip WHERE ip.issue_id = i.id AND ip.role = 'waiting_on')`,
		"issue not waiting, waiting on someone": `SELECT COUNT(*) FROM issues i WHERE i.status != 'waiting'
			AND EXISTS (SELECT 1 FROM issue_people ip WHERE ip.issue_id = i.id AND ip.role = 'waiting_on')`,
		"issue both picked and snoozed": `SELECT COUNT(*) FROM issues
			WHERE today_since IS NOT NULL AND snoozed_until IS NOT NULL`,
		"closed issue picked or snoozed": `SELECT COUNT(*) FROM issues WHERE status IN ('done','dropped')
			AND (today_since IS NOT NULL OR snoozed_until IS NOT NULL)`,
		"doing issue not picked, or snoozed": `SELECT COUNT(*) FROM issues WHERE status = 'doing'
			AND (today_since IS NULL OR snoozed_until IS NOT NULL)`,
		"live issue under a deleted parent": `SELECT COUNT(*) FROM issues c JOIN issues p ON p.id = c.parent_id
			WHERE c.deleted_at IS NULL AND p.deleted_at IS NOT NULL`,
		"deleted_at and deleted_with disagree": `SELECT COUNT(*) FROM issues
			WHERE (deleted_at IS NULL) != (deleted_with IS NULL)`,
		"one delete with two times": `SELECT COUNT(*) FROM (SELECT deleted_with FROM issues
			WHERE deleted_with IS NOT NULL GROUP BY deleted_with HAVING COUNT(DISTINCT deleted_at) > 1)`,
		"issue is its own ancestor": `WITH RECURSIVE up(start, id, depth) AS (
				SELECT id, parent_id, 1 FROM issues WHERE parent_id IS NOT NULL
				UNION ALL
				SELECT u.start, i.parent_id, u.depth + 1 FROM up u JOIN issues i ON i.id = u.id
				WHERE i.parent_id IS NOT NULL AND u.depth < 1000
			)
			SELECT COUNT(*) FROM up WHERE id = start`,
	}
	for rule, q := range zero {
		if n := count(t, s, q); n != 0 {
			return fmt.Sprintf("%s (%d rows)", rule, n)
		}
	}

	rows, err := s.db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	broken := rows.Next()
	rows.Close()
	if broken {
		return "foreign key check failed"
	}
	if !full {
		return ""
	}
	var ok string
	if err := s.db.QueryRow(`PRAGMA integrity_check`).Scan(&ok); err != nil || ok != "ok" {
		return fmt.Sprintf("integrity check: %q, %v", ok, err)
	}

	// Every issue is reachable through exactly one of the two listings.
	live, err := list(ctx, s, everyLive...)
	if err != nil {
		t.Fatal(err)
	}
	deleted, err := list(ctx, s, query.Is("deleted", true))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(live)+len(deleted), count(t, s, `SELECT COUNT(*) FROM issues`); got != want {
		return fmt.Sprintf("listings return %d live + %d deleted, table has %d", len(live), len(deleted), want)
	}
	for _, is := range live {
		if !is.DeletedAt.IsZero() {
			return fmt.Sprintf("issue %d listed as live but deleted", is.ID)
		}
	}

	livePage, err := s.ListProjects(ctx, query.View{Filters: []query.Filter{query.IsAny("status", ProjectStatuses())}})
	if err != nil {
		t.Fatal(err)
	}
	gone, err := s.ListProjects(ctx, query.View{Filters: []query.Filter{query.Is("deleted", true)}})
	if err != nil {
		t.Fatal(err)
	}
	projects := livePage.Items
	if got, want := len(projects)+len(gone.Items), count(t, s, `SELECT COUNT(*) FROM projects`); got != want {
		return fmt.Sprintf("project listings return %d, table has %d", got, want)
	}
	for _, p := range projects {
		want := count(t, s, fmt.Sprintf(`SELECT COUNT(*) FROM issues WHERE project_id = %d AND deleted_at IS NULL`, p.ID))
		if p.OpenIssues+p.ClosedIssues != want {
			return fmt.Sprintf("project %d counts %d issues, want %d live", p.ID, p.OpenIssues+p.ClosedIssues, want)
		}
	}

	// A live issue's detail shows only live sub-issues and comments.
	for _, is := range live {
		d, err := s.GetIssue(ctx, is.ID)
		if err != nil {
			t.Fatal(err)
		}
		if is.SubIssueCount != len(d.SubIssues) {
			return fmt.Sprintf("issue %d counts %d sub-issues, shows %d", is.ID, is.SubIssueCount, len(d.SubIssues))
		}
		for _, sub := range d.SubIssues {
			if !sub.DeletedAt.IsZero() {
				return fmt.Sprintf("issue %d shows deleted sub-issue %d", is.ID, sub.ID)
			}
		}
		want := count(t, s, fmt.Sprintf(`SELECT COUNT(*) FROM comments WHERE issue_id = %d AND deleted_at IS NULL`, is.ID))
		if len(d.Comments) != want {
			return fmt.Sprintf("issue %d shows %d comments, want %d live", is.ID, len(d.Comments), want)
		}
	}
	return ""
}
