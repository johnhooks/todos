package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"todos/internal/errs"
)

// RelationKind is a relation as seen from one of its issues.
type RelationKind string

const (
	RelationBlocks       RelationKind = "blocks"
	RelationBlockedBy    RelationKind = "blocked_by"
	RelationRelated      RelationKind = "related"
	RelationDuplicateOf  RelationKind = "duplicate_of"
	RelationDuplicatedBy RelationKind = "duplicated_by"
)

// relationOrder is how an issue's relations are listed.
var relationOrder = []RelationKind{RelationBlocks, RelationBlockedBy, RelationRelated, RelationDuplicateOf, RelationDuplicatedBy}

// Relation is another issue related to the one being read.
type Relation struct {
	Kind    RelationKind
	IssueID int64
	Title   string
	Status  Status
}

// relationRow is a stored relation: from blocks to, or from duplicates to.
// A related pair is stored with the lower id in from.
type relationRow struct {
	from, to int64
	kind     string
}

// toRow stores "issue kind other" in its one spelling.
func toRow(issue int64, kind RelationKind, other int64) (relationRow, error) {
	switch kind {
	case RelationBlocks:
		return relationRow{issue, other, "blocks"}, nil
	case RelationBlockedBy:
		return relationRow{other, issue, "blocks"}, nil
	case RelationRelated:
		return relationRow{min(issue, other), max(issue, other), "related"}, nil
	case RelationDuplicateOf:
		return relationRow{issue, other, "duplicate"}, nil
	}
	return relationRow{}, errs.Field("kind", "A relation must be blocks, blocked_by, related or duplicate_of.")
}

// side is the relation as seen from issue, one of its two ends.
func (r relationRow) side(issue int64) RelationKind {
	switch {
	case r.kind == "related":
		return RelationRelated
	case r.kind == "blocks" && issue == r.from:
		return RelationBlocks
	case r.kind == "blocks":
		return RelationBlockedBy
	case issue == r.from:
		return RelationDuplicateOf
	}
	return RelationDuplicatedBy
}

func (r relationRow) other(issue int64) int64 {
	if issue == r.from {
		return r.to
	}
	return r.from
}

// phrase describes the relation for a message, from issue's side.
func (r relationRow) phrase(issue int64) string {
	verb := map[RelationKind]string{
		RelationBlocks:       "blocks",
		RelationBlockedBy:    "is blocked by",
		RelationRelated:      "is related to",
		RelationDuplicateOf:  "is a duplicate of",
		RelationDuplicatedBy: "is duplicated by",
	}[r.side(issue)]
	return fmt.Sprintf("Issue %d %s issue %d", issue, verb, r.other(issue))
}

// AddRelation relates issueID to otherID as kind, read from issueID's side:
// blocks, blocked_by, related or duplicate_of. Marking an open or waiting
// issue a duplicate drops it in the same write.
func (s *Store) AddRelation(ctx context.Context, issueID int64, kind RelationKind, otherID int64) error {
	return s.write(ctx, "add_relation", func(tx *sql.Tx, now string) (bool, error) {
		rel, err := toRow(issueID, kind, otherID)
		if err != nil {
			return false, err
		}
		if issueID == otherID {
			return false, errs.Field("related_id", "An issue cannot be related to itself.")
		}
		for _, id := range []int64{issueID, otherID} {
			if _, err := liveIssue(ctx, tx, id); err != nil {
				return false, err
			}
		}
		existing, err := pairRelation(ctx, tx, issueID, otherID)
		if err != nil {
			return false, err
		}
		if existing != nil {
			return false, errs.New(errs.CodeConflict, existing.phrase(issueID)+" already; remove that relation first.")
		}
		switch rel.kind {
		case "blocks":
			if err := checkBlockingLoop(ctx, tx, rel); err != nil {
				return false, err
			}
		case "duplicate":
			if err := checkDuplicate(ctx, tx, rel); err != nil {
				return false, err
			}
		}

		if _, err := tx.ExecContext(ctx, `INSERT INTO issue_relations (issue_id, related_id, kind, created_at) VALUES (?, ?, ?, ?)`,
			rel.from, rel.to, rel.kind, now); err != nil {
			return false, fmt.Errorf("could not add relation, %w", err)
		}
		if err := recordRelation(ctx, tx, rel, RelationAdded, now); err != nil {
			return false, err
		}
		if rel.kind == "duplicate" {
			return true, dropDuplicate(ctx, tx, rel.from, now)
		}
		return true, nil
	}, slog.Int64("issue", issueID), slog.Int64("related", otherID))
}

// RemoveRelation removes whatever relation two issues have, given in either
// order. Neither issue's status changes.
func (s *Store) RemoveRelation(ctx context.Context, a, b int64) error {
	return s.write(ctx, "remove_relation", func(tx *sql.Tx, now string) (bool, error) {
		for _, id := range []int64{a, b} {
			if _, err := liveIssue(ctx, tx, id); err != nil {
				return false, err
			}
		}
		rel, err := pairRelation(ctx, tx, a, b)
		if err != nil {
			return false, err
		}
		if rel == nil {
			return false, errs.New(errs.CodeNotFound, fmt.Sprintf("Issues %d and %d are not related.", a, b))
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM issue_relations WHERE issue_id = ? AND related_id = ?`, rel.from, rel.to); err != nil {
			return false, fmt.Errorf("could not remove relation, %w", err)
		}
		return true, recordRelation(ctx, tx, *rel, RelationRemoved, now)
	}, slog.Int64("issue", a), slog.Int64("related", b))
}

// pairRelation returns the relation between a and b, or nil.
func pairRelation(ctx context.Context, tx *sql.Tx, a, b int64) (*relationRow, error) {
	var r relationRow
	err := tx.QueryRowContext(ctx, `SELECT issue_id, related_id, kind FROM issue_relations
		WHERE (issue_id = ? AND related_id = ?) OR (issue_id = ? AND related_id = ?)`, a, b, b, a).Scan(&r.from, &r.to, &r.kind)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("could not find relation, %w", err)
	}
	return &r, nil
}

// recordRelation touches both issues and records the change on each, from
// its own side.
func recordRelation(ctx context.Context, tx *sql.Tx, rel relationRow, kind ChangeKind, now string) error {
	for _, id := range []int64{rel.from, rel.to} {
		if err := touchIssue(ctx, tx, id, now); err != nil {
			return err
		}
		diff := [2]any{nil, string(rel.side(id))}
		if kind == RelationRemoved {
			diff = [2]any{diff[1], nil}
		}
		if err := record(ctx, tx, changeRow{kind: kind, issueID: id, relatedID: rel.other(id), fields: map[string][2]any{"relation": diff}}); err != nil {
			return err
		}
	}
	return nil
}

// checkBlockingLoop rejects rel when its blocked issue already blocks its
// blocker through live issues. Relations through deleted issues are hidden,
// so they do not count; restoring one may close a loop, which is accepted.
func checkBlockingLoop(ctx context.Context, tx *sql.Tx, rel relationRow) error {
	var found int
	err := tx.QueryRowContext(ctx, `WITH RECURSIVE reach(id) AS (
			SELECT ?
			UNION
			SELECT r.related_id FROM issue_relations r
			JOIN reach ON r.issue_id = reach.id
			JOIN issues i ON i.id = r.related_id
			WHERE r.kind = 'blocks' AND i.deleted_at IS NULL
		)
		SELECT COUNT(*) FROM reach WHERE id = ?`, rel.to, rel.from).Scan(&found)
	if err != nil {
		return fmt.Errorf("could not check blocking loop, %w", err)
	}
	if found > 0 {
		return errs.New(errs.CodeConflict, fmt.Sprintf("Issue %d already blocks issue %d through other issues, so it cannot be blocked by it.", rel.to, rel.from))
	}
	return nil
}

// checkDuplicate keeps duplicates one level deep: the duplicate has no
// original yet and no duplicates of its own, and the original is not itself a
// duplicate.
func checkDuplicate(ctx context.Context, tx *sql.Tx, rel relationRow) error {
	original := func(id int64) (int64, error) {
		var o int64
		err := tx.QueryRowContext(ctx, `SELECT related_id FROM issue_relations WHERE issue_id = ? AND kind = 'duplicate'`, id).Scan(&o)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return o, err
	}
	o, err := original(rel.from)
	if err != nil {
		return fmt.Errorf("could not check duplicate, %w", err)
	}
	if o != 0 {
		return errs.New(errs.CodeConflict, fmt.Sprintf("Issue %d is already a duplicate of issue %d.", rel.from, o))
	}
	if o, err = original(rel.to); err != nil {
		return fmt.Errorf("could not check duplicate, %w", err)
	}
	if o != 0 {
		return errs.New(errs.CodeConflict, fmt.Sprintf("Issue %d is a duplicate of issue %d; mark it a duplicate of %d instead.", rel.to, o, o))
	}
	var dups int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM issue_relations WHERE related_id = ? AND kind = 'duplicate'`, rel.from).Scan(&dups); err != nil {
		return fmt.Errorf("could not check duplicate, %w", err)
	}
	if dups > 0 {
		return errs.New(errs.CodeConflict, fmt.Sprintf("Issue %d has duplicates of its own, so it cannot be marked a duplicate.", rel.from))
	}
	return nil
}

// dropDuplicate drops an open or waiting duplicate the way an update would,
// so closed time and snooze follow the same rules.
func dropDuplicate(ctx context.Context, tx *sql.Tx, id int64, now string) error {
	old, err := liveIssue(ctx, tx, id)
	if err != nil {
		return err
	}
	if old.Status.closed() {
		return nil
	}
	row := old
	row.Status = StatusDropped
	if err := applyIssueRules(&old, &row, false, explicit{}, now); err != nil {
		return err
	}
	return saveIssue(ctx, tx, id, old, row, now)
}

// relationsFor returns id's relations to live issues, from id's side.
func (s *Store) relationsFor(ctx context.Context, id int64) ([]Relation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.issue_id, r.related_id, r.kind, i.title, i.status
		FROM issue_relations r
		JOIN issues i ON i.id = CASE WHEN r.issue_id = ? THEN r.related_id ELSE r.issue_id END
		WHERE (r.issue_id = ? OR r.related_id = ?) AND i.deleted_at IS NULL`, id, id, id)
	if err != nil {
		return nil, fmt.Errorf("could not load relations, %w", err)
	}
	defer rows.Close()
	var out []Relation
	for rows.Next() {
		var r relationRow
		var rel Relation
		var status string
		if err := rows.Scan(&r.from, &r.to, &r.kind, &rel.Title, &status); err != nil {
			return nil, fmt.Errorf("could not read relation, %w", err)
		}
		rel.Kind, rel.IssueID, rel.Status = r.side(id), r.other(id), Status(status)
		out = append(out, rel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("could not load relations, %w", err)
	}
	slices.SortFunc(out, func(a, b Relation) int {
		if d := slices.Index(relationOrder, a.Kind) - slices.Index(relationOrder, b.Kind); d != 0 {
			return d
		}
		return int(a.IssueID - b.IssueID)
	})
	return out, nil
}

// blocking is the SQL condition for a live blocker that is still open or
// waiting; b is the blocker and r its relation.
const blocking = `r.kind = 'blocks' AND b.deleted_at IS NULL AND b.status IN ('open','waiting')`

// blockersFor returns the ids of the issues currently blocking each of ids.
func (s *Store) blockersFor(ctx context.Context, ids []int64) (map[int64][]int64, error) {
	out := map[int64][]int64{}
	for batch := range slices.Chunk(ids, batchSize) {
		if err := s.blockersBatch(ctx, batch, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) blockersBatch(ctx context.Context, ids []int64, out map[int64][]int64) error {
	rows, err := s.db.QueryContext(ctx, `SELECT r.related_id, r.issue_id FROM issue_relations r
		JOIN issues b ON b.id = r.issue_id
		WHERE `+blocking+` AND r.related_id IN (`+placeholders(len(ids))+`) ORDER BY r.issue_id`, anys(ids)...)
	if err != nil {
		return fmt.Errorf("could not load blockers, %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, blocker int64
		if err := rows.Scan(&id, &blocker); err != nil {
			return fmt.Errorf("could not read blocker, %w", err)
		}
		out[id] = append(out[id], blocker)
	}
	return rows.Err()
}
