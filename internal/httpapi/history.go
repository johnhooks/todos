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
	v.Filters = append(v.Filters, query.Is("issue_id", issueID))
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
