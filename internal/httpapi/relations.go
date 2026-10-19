package httpapi

import (
	"net/http"

	"todos/internal/store"
)

func (s *Server) addRelation(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b relationBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	kind, err := present(b.Kind, "kind")
	if err != nil {
		return 0, nil, err
	}
	other, err := present(b.IssueID, "issue_id")
	if err != nil {
		return 0, nil, err
	}
	ctx := withMeta(r, b.meta)
	if err := s.svc.AddRelation(ctx, issueID, store.RelationKind(kind), other); err != nil {
		return 0, nil, err
	}
	return s.detail(ctx, http.StatusCreated, issueID)
}

func (s *Server) removeRelation(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	other, err := pathID(r.PathValue("other"), "other")
	if err != nil {
		return 0, nil, err
	}
	var b metaBody
	if err := decodeBody(r, &b, true); err != nil {
		return 0, nil, err
	}
	ctx := withMeta(r, b.meta)
	if err := s.svc.RemoveRelation(ctx, issueID, other); err != nil {
		return 0, nil, err
	}
	return s.detail(ctx, http.StatusOK, issueID)
}
