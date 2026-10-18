package store

import (
	"context"

	"todos/internal/query"
)

// Service is what the list can do, whichever way it is reached: the command
// line, the HTTP API and MCP call it, and *Store and a client of the HTTP API
// implement it. Where a write came from and why travel in ctx (WithVia,
// WithReason), and errors are errs values, so a caller reads both the same way
// from any implementation. Opening and closing belong to whoever builds one.
type Service interface {
	AddIssue(ctx context.Context, in NewIssue) (Issue, error)
	GetIssue(ctx context.Context, id int64) (IssueDetail, error)
	ListIssues(ctx context.Context, v query.View) (query.Page[Issue], error)
	UpdateIssue(ctx context.Context, id int64, p IssuePatch) (Issue, error)
	DeleteIssue(ctx context.Context, id int64) error
	RestoreIssue(ctx context.Context, id int64) error
	PurgeIssue(ctx context.Context, id int64) error

	AddComment(ctx context.Context, issueID int64, body string) (Comment, error)
	DeleteComment(ctx context.Context, id int64) error
	RestoreComment(ctx context.Context, id int64) error
	PurgeComment(ctx context.Context, id int64) error

	AddLabel(ctx context.Context, issueID int64, name string) error
	RemoveLabel(ctx context.Context, issueID int64, name string) error
	ListLabels(ctx context.Context) ([]LabelCount, error)

	AddLink(ctx context.Context, issueID int64, input string) (Link, error)
	RemoveLink(ctx context.Context, issueID int64, input string) (Link, error)

	AddRelation(ctx context.Context, issueID int64, kind RelationKind, otherID int64) error
	RemoveRelation(ctx context.Context, a, b int64) error

	CreateProject(ctx context.Context, in NewProject) (Project, error)
	GetProject(ctx context.Context, id int64) (Project, error)
	ProjectByName(ctx context.Context, name string) (Project, error)
	ListProjects(ctx context.Context, v query.View) (query.Page[Project], error)
	UpdateProject(ctx context.Context, id int64, p ProjectPatch) (Project, error)
	DeleteProject(ctx context.Context, id int64) error
	RestoreProject(ctx context.Context, id int64) error
	PurgeProject(ctx context.Context, id int64) error

	History(ctx context.Context, v query.View) (query.Page[Changeset], error)
}

var _ Service = (*Store)(nil)
