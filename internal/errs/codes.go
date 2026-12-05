package errs

import (
	"net/http"
	"strings"
)

// Code says what went wrong. It is a general code, or a domain, `_` and a
// kind. A Code is its own errors.Is target: errors.Is(err, errs.IssueDeleted).
// See docs/errors.md before adding one.
type Code string

func (c Code) Error() string { return string(c) }

// The domains a code may begin with. A general code never begins with one.
var domains = []string{"issue", "project", "person", "comment", "label", "link", "relation"}

// General codes, about the call or the program rather than a stored record.
const (
	Invalid          Code = "invalid"
	NotFound         Code = "not_found"
	Forbidden        Code = "forbidden"
	MethodNotAllowed Code = "method_not_allowed"
	TooLarge         Code = "too_large"
	Usage            Code = "usage"
	AddressInUse     Code = "address_in_use"
	UpgradeNeeded    Code = "upgrade_needed"
	Internal         Code = "internal"
)

// Domain codes, about a record judged against what is stored.
const (
	IssueNotFound   Code = "issue_not_found"
	IssueDeleted    Code = "issue_deleted"
	IssueNotDeleted Code = "issue_not_deleted"
	IssueStale      Code = "issue_stale"
	IssueCycle      Code = "issue_cycle"

	ProjectNotFound   Code = "project_not_found"
	ProjectDeleted    Code = "project_deleted"
	ProjectNotDeleted Code = "project_not_deleted"
	ProjectExists     Code = "project_exists"

	PersonNotFound   Code = "person_not_found"
	PersonDeleted    Code = "person_deleted"
	PersonNotDeleted Code = "person_not_deleted"
	PersonExists     Code = "person_exists"
	PersonStale      Code = "person_stale"

	CommentNotFound   Code = "comment_not_found"
	CommentDeleted    Code = "comment_deleted"
	CommentNotDeleted Code = "comment_not_deleted"

	LabelNotFound Code = "label_not_found"

	LinkNotFound Code = "link_not_found"
	LinkExists   Code = "link_exists"

	RelationNotFound Code = "relation_not_found"
	RelationExists   Code = "relation_exists"
	RelationCycle    Code = "relation_cycle"
	RelationChain    Code = "relation_chain"
)

// Codes is every code, in the order above.
var Codes = []Code{
	Invalid, NotFound, Forbidden, MethodNotAllowed, TooLarge, Usage, AddressInUse, UpgradeNeeded, Internal,
	IssueNotFound, IssueDeleted, IssueNotDeleted, IssueStale, IssueCycle,
	ProjectNotFound, ProjectDeleted, ProjectNotDeleted, ProjectExists,
	PersonNotFound, PersonDeleted, PersonNotDeleted, PersonExists, PersonStale,
	CommentNotFound, CommentDeleted, CommentNotDeleted,
	LabelNotFound,
	LinkNotFound, LinkExists,
	RelationNotFound, RelationExists, RelationCycle, RelationChain,
}

// Kind returns what follows a code's domain, or the whole of a general code.
// It matches the domain list, not a suffix: issue_not_deleted is not_deleted.
func Kind(c Code) string {
	for _, d := range domains {
		if kind, ok := strings.CutPrefix(string(c), d+"_"); ok {
			return kind
		}
	}
	return string(c)
}

// statuses is keyed by a code's kind, so a new domain code needs no row.
// usage, address_in_use and upgrade_needed arise outside a request.
var statuses = map[string]int{
	"invalid":            http.StatusBadRequest,
	"not_found":          http.StatusNotFound,
	"deleted":            http.StatusConflict,
	"not_deleted":        http.StatusConflict,
	"exists":             http.StatusConflict,
	"stale":              http.StatusConflict,
	"cycle":              http.StatusConflict,
	"chain":              http.StatusConflict,
	"forbidden":          http.StatusForbidden,
	"method_not_allowed": http.StatusMethodNotAllowed,
	"too_large":          http.StatusRequestEntityTooLarge,
	"internal":           http.StatusInternalServerError,
}

// Status is the HTTP status that answers a code, set by its kind, for the API
// and the pages alike.
func Status(code Code) int {
	if s, ok := statuses[Kind(code)]; ok {
		return s
	}
	return http.StatusInternalServerError
}
