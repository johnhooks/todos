package httpapi

import (
	"context"
	"net/http"

	"todos/internal/store"
)

func (s *Server) addComment(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b commentBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	text, err := present(b.Body, "body")
	if err != nil {
		return 0, nil, err
	}
	c, err := s.svc.AddComment(withMeta(r, b.meta), issueID, text)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, toComment(c), nil
}

func (s *Server) editComment(r *http.Request) (int, any, error) {
	commentID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b commentPatchBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	p, err := b.patch()
	if err != nil {
		return 0, nil, err
	}
	c, err := s.svc.EditComment(withMeta(r, b.meta), commentID, p)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toComment(c), nil
}

func (s *Server) commentWrite(op func(context.Context, int64) (store.Comment, error)) handler {
	return func(r *http.Request) (int, any, error) {
		commentID, err := id(r)
		if err != nil {
			return 0, nil, err
		}
		var b metaBody
		if err := decodeBody(r, &b, true); err != nil {
			return 0, nil, err
		}
		c, err := op(withMeta(r, b.meta), commentID)
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, toComment(c), nil
	}
}
