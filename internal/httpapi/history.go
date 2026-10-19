package httpapi

import (
	"net/http"

	"todos/internal/query"
)

func (s *Server) issueHistory(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	v, err := view(r)
	if err != nil {
		return 0, nil, err
	}
	// The returned view already includes the path constraint. Reuse it,
	// while retaining conflicting or invalid caller filters for validation.
	constrained := false
	for _, f := range v.Filters {
		if f.Field == "issue_id" && f.Operator == query.OpIs {
			if value, ok := query.ToID(f.Value); ok && value == issueID {
				constrained = true
				break
			}
		}
	}
	if !constrained {
		v.Filters = append(v.Filters, query.Is("issue_id", issueID))
	}
	p, err := s.svc.History(r.Context(), v)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toPage(p, toChangeset), nil
}

func (s *Server) history(r *http.Request) (int, any, error) {
	v, err := view(r)
	if err != nil {
		return 0, nil, err
	}
	p, err := s.svc.History(r.Context(), v)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toPage(p, toChangeset), nil
}
