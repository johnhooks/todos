package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
)

type ProjectStatus string

const (
	ProjectActive  ProjectStatus = "active"
	ProjectPaused  ProjectStatus = "paused"
	ProjectDone    ProjectStatus = "done"
	ProjectDropped ProjectStatus = "dropped"
)

func ProjectStatuses() []ProjectStatus {
	return []ProjectStatus{ProjectActive, ProjectPaused, ProjectDone, ProjectDropped}
}

func (s ProjectStatus) valid() bool { return slices.Contains(ProjectStatuses(), s) }

func (s ProjectStatus) closed() bool { return s == ProjectDone || s == ProjectDropped }

// ProjectColor is one of Live's clip colours, which a project is drawn in.
type ProjectColor string

const (
	ColorRose     ProjectColor = "rose"
	ColorOrange   ProjectColor = "orange"
	ColorOchre    ProjectColor = "ochre"
	ColorYellow   ProjectColor = "yellow"
	ColorLime     ProjectColor = "lime"
	ColorGreen    ProjectColor = "green"
	ColorMint     ProjectColor = "mint"
	ColorAqua     ProjectColor = "aqua"
	ColorSky      ProjectColor = "sky"
	ColorBlue     ProjectColor = "blue"
	ColorLavender ProjectColor = "lavender"
	ColorViolet   ProjectColor = "violet"
	ColorMagenta  ProjectColor = "magenta"
	ColorWhite    ProjectColor = "white"
)

// ProjectColors are the colours in the order new projects take them.
func ProjectColors() []ProjectColor {
	return []ProjectColor{ColorRose, ColorOrange, ColorOchre, ColorYellow, ColorLime, ColorGreen, ColorMint,
		ColorAqua, ColorSky, ColorBlue, ColorLavender, ColorViolet, ColorMagenta, ColorWhite}
}

type Project struct {
	ID           int64
	Name         string
	Description  string
	Status       ProjectStatus
	TargetOn     string
	Color        ProjectColor // assigned when the project is created, and never changed
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ClosedAt     time.Time
	DeletedAt    time.Time // zero while live
	OpenIssues   int       // not done or dropped
	ClosedIssues int       // done or dropped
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
	Color       ProjectColor // set on create; no patch reaches it
	ClosedAt    string
	DeletedAt   string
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
		var err error
		if row.Color, err = nextColor(ctx, tx); err != nil {
			return false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO projects (name, name_key, description, status, target_on, color, created_at, updated_at, closed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row.Name, fold(row.Name), row.Description, string(row.Status), nullString(row.TargetOn), string(row.Color), now, now, nullString(row.ClosedAt))
		if err != nil {
			return false, fmt.Errorf("could not insert project, %w", err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return false, err
		}
		return true, record(ctx, tx, changeRow{kind: ProjectCreated, projectID: id, fields: diffFields(projectRow{}.fields(), row.fields())})
	}, newID("project", &id))
	if err != nil {
		return Project{}, err
	}
	return s.project(ctx, id)
}

func (s *Store) UpdateProject(ctx context.Context, id int64, p ProjectPatch) (Project, error) {
	err := s.write(ctx, "update_project", func(tx *sql.Tx, now string) (bool, error) {
		old, err := liveProject(ctx, tx, id)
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
		_, err = tx.ExecContext(ctx, `UPDATE projects SET name = ?, name_key = ?, description = ?, status = ?, target_on = ?, updated_at = ?, closed_at = ?
			WHERE id = ?`,
			row.Name, fold(row.Name), row.Description, string(row.Status), nullString(row.TargetOn), now, nullString(row.ClosedAt), id)
		if err != nil {
			return false, fmt.Errorf("could not update project, %w", err)
		}
		return true, record(ctx, tx, changeRow{kind: ProjectUpdated, projectID: id, fields: diffFields(old.fields(), row.fields())})
	}, slog.Int64("project", id))
	if err != nil {
		return Project{}, err
	}
	return s.project(ctx, id)
}

func applyProjectRules(ctx context.Context, tx *sql.Tx, id int64, old, row *projectRow, isNew bool, now string) error {
	var err error
	if row.Name, err = setLine(isNew, old.Name, "name", "Name", row.Name, true); err != nil {
		return err
	}
	// Checked only when the name is set, so a project named before the rule
	// can still be edited and renamed.
	if (isNew || row.Name != old.Name) && allDigits(row.Name) {
		return errs.Field("name", "Project name cannot be only digits; it would be read as an id.")
	}
	if row.Description, err = setText(isNew, old.Description, "description", "Description", row.Description); err != nil {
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

	// A deleted project keeps its name until it is purged, so a restore cannot collide.
	var clashDeleted sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT deleted_at FROM projects WHERE name_key = ? AND id != ?`, fold(row.Name), id).Scan(&clashDeleted)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil
	case err != nil:
		return fmt.Errorf("could not check project name, %w", err)
	case clashDeleted.Valid:
		return errs.NewField(errs.ProjectExists, "name", fmt.Sprintf("A deleted project is named %q; restore or purge it.", row.Name))
	}
	return errs.NewField(errs.ProjectExists, "name", fmt.Sprintf("A project named %q already exists.", row.Name))
}

// nextColor is the colour the fewest live projects have, the earliest in
// ProjectColors on a tie, so projects differ until every colour is in use.
func nextColor(ctx context.Context, tx *sql.Tx) (ProjectColor, error) {
	rows, err := tx.QueryContext(ctx, `SELECT color, COUNT(*) FROM projects WHERE deleted_at IS NULL GROUP BY color`)
	if err != nil {
		return "", fmt.Errorf("could not count project colours, %w", err)
	}
	defer func() { _ = rows.Close() }()
	used := map[ProjectColor]int{}
	for rows.Next() {
		var color string
		var n int
		if err := rows.Scan(&color, &n); err != nil {
			return "", fmt.Errorf("could not count project colours, %w", err)
		}
		used[ProjectColor(color)] = n
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("could not count project colours, %w", err)
	}
	colors := ProjectColors()
	next := colors[0]
	for _, c := range colors[1:] {
		if used[c] < used[next] {
			next = c
		}
	}
	return next, nil
}

func allDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// ProjectByName finds a live or deleted project by its name ignoring case.
// Names are unique across both, so there is at most one.
func (s *Store) ProjectByName(ctx context.Context, name string) (_ Project, err error) {
	defer s.logRead(ctx, "project_by_name", time.Now(), &err)
	var id int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM projects WHERE name_key = ?`, fold(strings.TrimSpace(name))).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, errs.New(errs.ProjectNotFound, fmt.Sprintf("Project %q does not exist.", strings.TrimSpace(name)))
	}
	if err != nil {
		return Project{}, errs.Unexpected(fmt.Errorf("could not find project, %w", err))
	}
	return s.project(ctx, id)
}

func loadProjectRow(ctx context.Context, q queryer, id int64) (projectRow, error) {
	var r projectRow
	var target, closed, deleted sql.NullString
	var status, color string
	err := q.QueryRowContext(ctx, `SELECT name, description, status, target_on, color, closed_at, deleted_at FROM projects WHERE id = ?`, id).
		Scan(&r.Name, &r.Description, &status, &target, &color, &closed, &deleted)
	if errors.Is(err, sql.ErrNoRows) {
		return r, errs.New(errs.ProjectNotFound, fmt.Sprintf("Project %d does not exist.", id))
	}
	if err != nil {
		return r, fmt.Errorf("could not load project, %w", err)
	}
	r.Status, r.Color = ProjectStatus(status), ProjectColor(color)
	r.TargetOn, r.ClosedAt, r.DeletedAt = target.String, closed.String, deleted.String
	return r, nil
}

// liveProject loads a project for a write, refusing one that is deleted.
func liveProject(ctx context.Context, q queryer, id int64) (projectRow, error) {
	r, err := loadProjectRow(ctx, q, id)
	if err != nil {
		return r, err
	}
	if r.DeletedAt != "" {
		return r, errs.New(errs.ProjectDeleted, fmt.Sprintf("Project %d is deleted.", id))
	}
	return r, nil
}

func projectExists(ctx context.Context, q queryer, id int64) error {
	if id == 0 {
		return nil
	}
	if _, err := liveProject(ctx, q, id); err != nil {
		var e *errs.Error
		if errors.As(err, &e) && (e.Code == errs.ProjectNotFound || e.Code == errs.ProjectDeleted) {
			return errs.NewField(e.Code, "project_id", e.Msg)
		}
		return err
	}
	return nil
}

const projectColumns = `p.id, p.name, p.description, p.status, p.target_on, p.created_at, p.updated_at, p.closed_at, p.deleted_at, p.color,
	(SELECT COUNT(*) FROM issues i WHERE i.project_id = p.id AND i.deleted_at IS NULL AND i.status IN ('open','doing','waiting')),
	(SELECT COUNT(*) FROM issues i WHERE i.project_id = p.id AND i.deleted_at IS NULL AND i.status IN ('done','dropped'))`

func scanProject(sc interface{ Scan(...any) error }, extra ...any) (Project, error) {
	var p Project
	var status, created, updated, color string
	var target, closed, deleted sql.NullString
	if err := sc.Scan(append([]any{&p.ID, &p.Name, &p.Description, &status, &target, &created, &updated, &closed, &deleted, &color, &p.OpenIssues, &p.ClosedIssues}, extra...)...); err != nil {
		return p, err
	}
	p.Status, p.Color = ProjectStatus(status), ProjectColor(color)
	p.TargetOn = target.String
	p.CreatedAt, p.UpdatedAt = parseTime(created), parseTime(updated)
	if closed.Valid {
		p.ClosedAt = parseTime(closed.String)
	}
	if deleted.Valid {
		p.DeletedAt = parseTime(deleted.String)
	}
	return p, nil
}

func (s *Store) GetProject(ctx context.Context, id int64) (_ Project, err error) {
	defer s.logRead(ctx, "get_project", time.Now(), &err, slog.Int64("project", id))
	return s.project(ctx, id)
}

func (s *Store) project(ctx context.Context, id int64) (Project, error) {
	p, err := scanProject(s.db.QueryRowContext(ctx, `SELECT `+projectColumns+` FROM projects p WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, errs.New(errs.ProjectNotFound, fmt.Sprintf("Project %d does not exist.", id))
	}
	if err != nil {
		return p, errs.Unexpected(fmt.Errorf("could not get project, %w", err), slog.Int64("project", id))
	}
	return p, nil
}

// ListProjects returns the page of projects the view asks for; see
// projectView for its fields.
func (s *Store) ListProjects(ctx context.Context, v query.View) (_ query.Page[Project], err error) {
	defer s.logRead(ctx, "list_projects", time.Now(), &err)
	attrs := []slog.Attr{slog.String("op", "list_projects")}
	c, err := query.Compile(v, s.projectView())
	if err != nil {
		return query.Page[Project]{}, err
	}
	where := ""
	if c.Where != "" {
		where = " WHERE " + c.Where
	}
	if c.Skip() {
		total, err := s.countProjects(ctx, where, c.Args)
		return query.NewPage([]Project{}, total, c.View), err
	}

	// The window count is taken before LIMIT, so the total and the page come
	// from one statement and always agree.
	q := `SELECT ` + projectColumns + `, COUNT(*) OVER () FROM projects p` + where + " ORDER BY " + c.OrderBy
	args := c.Args
	if c.Limit > 0 {
		q += " LIMIT ? OFFSET ?"
		args = append(slices.Clone(args), c.Limit, c.Offset)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return query.Page[Project]{}, errs.Unexpected(fmt.Errorf("could not list projects, %w", err), attrs...)
	}
	defer rows.Close()

	out := []Project{}
	total := 0
	for rows.Next() {
		p, err := scanProject(rows, &total)
		if err != nil {
			return query.Page[Project]{}, errs.Unexpected(fmt.Errorf("could not read project, %w", err), attrs...)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return query.Page[Project]{}, errs.Unexpected(fmt.Errorf("could not list projects, %w", err), attrs...)
	}
	// A page past the end has no rows to carry the count.
	if len(out) == 0 && c.Offset > 0 {
		if total, err = s.countProjects(ctx, where, c.Args); err != nil {
			return query.Page[Project]{}, err
		}
	}
	return query.NewPage(out, total, c.View), nil
}

func (s *Store) countProjects(ctx context.Context, where string, args []any) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects p`+where, args...).Scan(&n); err != nil {
		return 0, errs.Unexpected(fmt.Errorf("could not count projects, %w", err), slog.String("op", "list_projects"))
	}
	return n, nil
}

// DeleteProject marks a project deleted. Its issues keep it until a purge.
func (s *Store) DeleteProject(ctx context.Context, id int64) error {
	return s.write(ctx, "delete_project", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := liveProject(ctx, tx, id); err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE projects SET deleted_at = ? WHERE id = ?`, now, id); err != nil {
			return false, fmt.Errorf("could not delete project, %w", err)
		}
		return true, record(ctx, tx, changeRow{kind: ProjectDeleted, projectID: id})
	}, slog.Int64("project", id))
}

func (s *Store) RestoreProject(ctx context.Context, id int64) error {
	return s.write(ctx, "restore_project", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := deletedProject(ctx, tx, id); err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE projects SET deleted_at = NULL WHERE id = ?`, id); err != nil {
			return false, fmt.Errorf("could not restore project, %w", err)
		}
		return true, record(ctx, tx, changeRow{kind: ProjectRestored, projectID: id})
	}, slog.Int64("project", id))
}

// PurgeProject permanently removes a deleted project and takes it off its issues.
func (s *Store) PurgeProject(ctx context.Context, id int64) error {
	return s.write(ctx, "purge_project", func(tx *sql.Tx, now string) (bool, error) {
		if _, err := deletedProject(ctx, tx, id); err != nil {
			return false, err
		}
		held, err := idsWhere(ctx, tx, `project_id = ?`, id)
		if err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE issues SET revision = revision + 1, project_id = NULL, updated_at = ? WHERE project_id = ?`, now, id); err != nil {
			return false, fmt.Errorf("could not clear project from issues, %w", err)
		}
		for _, issue := range held {
			c := changeRow{kind: IssueUpdated, issueID: issue.(int64), fields: map[string][2]any{"project_id": {id, nil}}}
			if err := record(ctx, tx, c); err != nil {
				return false, err
			}
		}
		// Only project events set project_id, so its issues' events stay.
		if _, err := tx.ExecContext(ctx, `DELETE FROM changes WHERE project_id = ?`, id); err != nil {
			return false, fmt.Errorf("could not erase project history, %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id); err != nil {
			return false, fmt.Errorf("could not purge project, %w", err)
		}
		return true, pruneChangesets(ctx, tx)
	}, slog.Int64("project", id))
}

func deletedProject(ctx context.Context, q queryer, id int64) (projectRow, error) {
	r, err := loadProjectRow(ctx, q, id)
	if err != nil {
		return r, err
	}
	if r.DeletedAt == "" {
		return r, errs.New(errs.ProjectNotDeleted, fmt.Sprintf("Project %d is not deleted.", id))
	}
	return r, nil
}
