package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"todos/internal/errs"
)

type ProjectStatus string

const (
	ProjectActive  ProjectStatus = "active"
	ProjectPaused  ProjectStatus = "paused"
	ProjectDone    ProjectStatus = "done"
	ProjectDropped ProjectStatus = "dropped"
)

func (s ProjectStatus) valid() bool {
	switch s {
	case ProjectActive, ProjectPaused, ProjectDone, ProjectDropped:
		return true
	}
	return false
}

func (s ProjectStatus) closed() bool { return s == ProjectDone || s == ProjectDropped }

type Project struct {
	ID           int64
	Name         string
	Description  string
	Status       ProjectStatus
	TargetOn     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ClosedAt     time.Time
	OpenIssues   int // open or waiting
	ClosedIssues int // done or dropped
}

type NewProject struct {
	Name        string
	Description string
	Status      ProjectStatus // default active
	TargetOn    string
}

type ProjectPatch struct {
	Name        *string
	Description *string
	Status      *ProjectStatus
	TargetOn    *string
}

type projectRow struct {
	Name        string
	Description string
	Status      ProjectStatus
	TargetOn    string
	ClosedAt    string
}

func (s *Store) CreateProject(ctx context.Context, in NewProject) (Project, error) {
	var id int64
	err := s.write(ctx, "create_project", func(tx *sql.Tx, now string) (bool, error) {
		row := projectRow{Name: in.Name, Description: in.Description, Status: in.Status, TargetOn: in.TargetOn}
		if row.Status == "" {
			row.Status = ProjectActive
		}
		if err := applyProjectRules(ctx, tx, 0, &projectRow{}, &row, true, now); err != nil {
			return false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO projects (name, description, status, target_on, created_at, updated_at, closed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			row.Name, row.Description, string(row.Status), nullString(row.TargetOn), now, now, nullString(row.ClosedAt))
		if err != nil {
			return false, fmt.Errorf("could not insert project, %w", err)
		}
		id, err = res.LastInsertId()
		return true, err
	})
	if err != nil {
		return Project{}, err
	}
	return s.GetProject(ctx, id)
}

func (s *Store) UpdateProject(ctx context.Context, id int64, p ProjectPatch) (Project, error) {
	err := s.write(ctx, "update_project", func(tx *sql.Tx, now string) (bool, error) {
		old, err := loadProjectRow(ctx, tx, id)
		if err != nil {
			return false, err
		}
		row := old
		if p.Name != nil {
			row.Name = *p.Name
		}
		if p.Description != nil {
			row.Description = *p.Description
		}
		if p.Status != nil {
			row.Status = *p.Status
		}
		if p.TargetOn != nil {
			row.TargetOn = *p.TargetOn
		}
		if err := applyProjectRules(ctx, tx, id, &old, &row, false, now); err != nil {
			return false, err
		}
		if row == old {
			return false, nil
		}
		_, err = tx.ExecContext(ctx, `UPDATE projects SET name = ?, description = ?, status = ?, target_on = ?, updated_at = ?, closed_at = ?
			WHERE id = ?`,
			row.Name, row.Description, string(row.Status), nullString(row.TargetOn), now, nullString(row.ClosedAt), id)
		if err != nil {
			return false, fmt.Errorf("could not update project, %w", err)
		}
		return true, nil
	}, slog.Int64("project", id))
	if err != nil {
		return Project{}, err
	}
	return s.GetProject(ctx, id)
}

func applyProjectRules(ctx context.Context, tx *sql.Tx, id int64, old, row *projectRow, isNew bool, now string) error {
	var err error
	if row.Name, err = singleLine("name", "Name", row.Name, true); err != nil {
		return err
	}
	if !row.Status.valid() {
		return errs.Field("status", "Status must be active, paused, done or dropped.")
	}
	if err := validDate("target_on", "Target date", row.TargetOn); err != nil {
		return err
	}
	if row.Status.closed() {
		if isNew || !old.Status.closed() {
			row.ClosedAt = now
		}
	} else {
		row.ClosedAt = ""
	}

	var clash int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects WHERE name = ? AND id != ?`, row.Name, id).Scan(&clash)
	if err != nil {
		return fmt.Errorf("could not check project name, %w", err)
	}
	if clash > 0 {
		return &errs.Error{Code: errs.CodeConflict, Safe: true, Field: "name", Msg: fmt.Sprintf("A project named %q already exists.", row.Name)}
	}
	return nil
}

func loadProjectRow(ctx context.Context, q queryer, id int64) (projectRow, error) {
	var r projectRow
	var target, closed sql.NullString
	var status string
	err := q.QueryRowContext(ctx, `SELECT name, description, status, target_on, closed_at FROM projects WHERE id = ?`, id).
		Scan(&r.Name, &r.Description, &status, &target, &closed)
	if errors.Is(err, sql.ErrNoRows) {
		return r, errs.New(errs.CodeNotFound, fmt.Sprintf("Project %d does not exist.", id))
	}
	if err != nil {
		return r, fmt.Errorf("could not load project, %w", err)
	}
	r.Status = ProjectStatus(status)
	r.TargetOn, r.ClosedAt = target.String, closed.String
	return r, nil
}

func projectExists(ctx context.Context, q queryer, id int64) error {
	if id == 0 {
		return nil
	}
	if _, err := loadProjectRow(ctx, q, id); err != nil {
		if errors.Is(err, errs.NotFound) {
			return errs.Field("project_id", fmt.Sprintf("Project %d does not exist.", id))
		}
		return err
	}
	return nil
}

const projectColumns = `p.id, p.name, p.description, p.status, p.target_on, p.created_at, p.updated_at, p.closed_at,
	(SELECT COUNT(*) FROM issues i WHERE i.project_id = p.id AND i.status IN ('open','waiting')),
	(SELECT COUNT(*) FROM issues i WHERE i.project_id = p.id AND i.status IN ('done','dropped'))`

func scanProject(sc interface{ Scan(...any) error }) (Project, error) {
	var p Project
	var status, created, updated string
	var target, closed sql.NullString
	if err := sc.Scan(&p.ID, &p.Name, &p.Description, &status, &target, &created, &updated, &closed, &p.OpenIssues, &p.ClosedIssues); err != nil {
		return p, err
	}
	p.Status = ProjectStatus(status)
	p.TargetOn = target.String
	p.CreatedAt, p.UpdatedAt = parseTime(created), parseTime(updated)
	if closed.Valid {
		p.ClosedAt = parseTime(closed.String)
	}
	return p, nil
}

func (s *Store) GetProject(ctx context.Context, id int64) (Project, error) {
	p, err := scanProject(s.db.QueryRowContext(ctx, `SELECT `+projectColumns+` FROM projects p WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, errs.New(errs.CodeNotFound, fmt.Sprintf("Project %d does not exist.", id))
	}
	if err != nil {
		return p, errs.Unexpected(fmt.Errorf("could not get project, %w", err), slog.Int64("project", id))
	}
	return p, nil
}

// ListProjects returns projects with the given statuses, active and paused by default.
func (s *Store) ListProjects(ctx context.Context, statuses ...ProjectStatus) ([]Project, error) {
	if len(statuses) == 0 {
		statuses = []ProjectStatus{ProjectActive, ProjectPaused}
	}
	args := make([]any, len(statuses))
	for i, st := range statuses {
		args[i] = string(st)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+projectColumns+` FROM projects p
		WHERE p.status IN (`+placeholders(len(args))+`)
		ORDER BY p.target_on IS NULL, p.target_on, p.name`, args...)
	if err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not list projects, %w", err))
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, errs.Unexpected(fmt.Errorf("could not read project, %w", err))
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Unexpected(fmt.Errorf("could not list projects, %w", err))
	}
	return out, nil
}
