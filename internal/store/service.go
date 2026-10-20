package store

import (
	"context"

	"todos/internal/query"
)

type Issues interface {
	AddIssue(ctx context.Context, in NewIssue) (Issue, error)
	GetIssue(ctx context.Context, id int64) (IssueDetail, error)
	ListIssues(ctx context.Context, v query.View) (query.Page[Issue], error)
	UpdateIssue(ctx context.Context, id int64, p IssuePatch) (Issue, error)
	DeleteIssue(ctx context.Context, id int64) error
	RestoreIssue(ctx context.Context, id int64) error
	PurgeIssue(ctx context.Context, id int64) error
}

type Comments interface {
	AddComment(ctx context.Context, issueID int64, body string) (Comment, error)
	DeleteComment(ctx context.Context, id int64) (Comment, error)
	RestoreComment(ctx context.Context, id int64) (Comment, error)
	PurgeComment(ctx context.Context, id int64) error
}

type Labels interface {
	AddLabel(ctx context.Context, issueID int64, name string) error
	RemoveLabel(ctx context.Context, issueID int64, name string) error
	ListLabels(ctx context.Context) ([]LabelCount, error)
}

type Links interface {
	AddLink(ctx context.Context, issueID int64, input string) (Link, error)
	RemoveLink(ctx context.Context, issueID int64, input string) (Link, error)
}

type Relations interface {
	AddRelation(ctx context.Context, issueID int64, kind RelationKind, otherID int64) error
	RemoveRelation(ctx context.Context, a, b int64) error
}

type Projects interface {
	CreateProject(ctx context.Context, in NewProject) (Project, error)
	GetProject(ctx context.Context, id int64) (Project, error)
	ProjectByName(ctx context.Context, name string) (Project, error)
	ListProjects(ctx context.Context, v query.View) (query.Page[Project], error)
	UpdateProject(ctx context.Context, id int64, p ProjectPatch) (Project, error)
	DeleteProject(ctx context.Context, id int64) error
	RestoreProject(ctx context.Context, id int64) error
	PurgeProject(ctx context.Context, id int64) error
}

type People interface {
	CreatePerson(ctx context.Context, in NewPerson) (Person, error)
	GetPerson(ctx context.Context, id int64) (Person, error)
	PersonByName(ctx context.Context, name string) (Person, error)
	ListPeople(ctx context.Context, v query.View) (query.Page[Person], error)
	UpdatePerson(ctx context.Context, id int64, p PersonPatch) (Person, error)
	DeletePerson(ctx context.Context, id int64) error
	RestorePerson(ctx context.Context, id int64) error
	PurgePerson(ctx context.Context, id int64) error
}

type History interface {
	History(ctx context.Context, v query.View) (query.Page[Changeset], error)
}

// Service is the list's operations, one interface per kind of record, for a
// caller that offers them all: the command line and the HTTP server. Other
// callers take the one interface they use. *Store and a client of the HTTP
// API implement them all. Where a write came from and why travel in ctx
// (WithVia, WithReason), and errors are errs values, so a caller reads both
// the same way from any implementation. Opening and closing belong to
// whoever builds one.
type Service interface {
	Issues
	Comments
	Labels
	Links
	Relations
	Projects
	History
}

var _ Service = (*Store)(nil)

// People joins Service once the HTTP API serves it, since the HTTP client
// implements every Service.
var _ People = (*Store)(nil)
