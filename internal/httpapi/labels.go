package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"todos/internal/errs"
)

func (s *Server) labelWrite(op func(context.Context, int64, string) error) handler {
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
		if err := op(ctx, issueID, r.PathValue("name")); err != nil {
			return 0, nil, err
		}
		return s.detail(ctx, http.StatusOK, issueID)
	}
}

func (s *Server) listLabels(r *http.Request) (int, any, error) {
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return 0, nil, errs.Field("query", "The query is not valid.")
	}
	for key := range params {
		return 0, nil, errs.Field(key, fmt.Sprintf("%s is not a parameter this route takes.", key))
	}
	labels, err := s.svc.ListLabels(r.Context())
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, each(labels, toLabel), nil
}
