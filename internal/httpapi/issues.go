package httpapi

import (
	"context"
	"net/http"
)

// detail answers with the issue as it now reads.
func (s *Server) detail(ctx context.Context, status int, issueID int64) (int, any, error) {
	d, err := s.svc.GetIssue(ctx, issueID)
	if err != nil {
		return 0, nil, err
	}
	return status, toDetail(d), nil
}

func (s *Server) listIssues(r *http.Request) (int, any, error) {
	v, err := view(r)
	if err != nil {
		return 0, nil, err
	}
	p, err := s.svc.ListIssues(r.Context(), v)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toPage(p, toIssue), nil
}

func (s *Server) addIssue(r *http.Request) (int, any, error) {
	var b newIssueBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	in, err := b.issue()
	if err != nil {
		return 0, nil, err
	}
	ctx := withMeta(r, b.meta)
	is, err := s.svc.AddIssue(ctx, in)
	if err != nil {
		return 0, nil, err
	}
	return s.detail(ctx, http.StatusCreated, is.ID)
}

func (s *Server) getIssue(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	return s.detail(r.Context(), http.StatusOK, issueID)
}

func (s *Server) updateIssue(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b issuePatchBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	p, err := b.patch()
	if err != nil {
		return 0, nil, err
	}
	ctx := withMeta(r, b.meta)
	if _, err := s.svc.UpdateIssue(ctx, issueID, p); err != nil {
		return 0, nil, err
	}
	return s.detail(ctx, http.StatusOK, issueID)
}

// issueWrite runs a write that takes only the issue, and answers with it.
func (s *Server) issueWrite(op func(context.Context, int64) error) handler {
	return func(r *http.Request) (int, any, error) {
		issueID, err := id(r)
		if err != nil {
			return 0, nil, err
		}
		var b metaBody
		if err := decodeBody(r, &b, true); err != nil {
			return 0, nil, err
		}
		ctx := withMeta(r, b.meta)
		if err := op(ctx, issueID); err != nil {
			return 0, nil, err
		}
		return s.detail(ctx, http.StatusOK, issueID)
	}
}
