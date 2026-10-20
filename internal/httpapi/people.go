package httpapi

import (
	"context"
	"net/http"
)

func (s *Server) person(ctx context.Context, status int, personID int64) (int, any, error) {
	p, err := s.svc.GetPerson(ctx, personID)
	if err != nil {
		return 0, nil, err
	}
	return status, toPerson(p), nil
}

func (s *Server) listPeople(r *http.Request) (int, any, error) {
	v, err := view(r)
	if err != nil {
		return 0, nil, err
	}
	p, err := s.svc.ListPeople(r.Context(), v)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toPage(p, toPerson), nil
}

func (s *Server) addPerson(r *http.Request) (int, any, error) {
	var b newPersonBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	p, err := s.svc.CreatePerson(withMeta(r, b.meta), b.person())
	if err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, toPerson(p), nil
}

func (s *Server) personByName(r *http.Request) (int, any, error) {
	p, err := s.svc.PersonByName(r.Context(), r.PathValue("name"))
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toPerson(p), nil
}

func (s *Server) getPerson(r *http.Request) (int, any, error) {
	personID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	return s.person(r.Context(), http.StatusOK, personID)
}

func (s *Server) updatePerson(r *http.Request) (int, any, error) {
	personID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b personPatchBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	patch, err := b.patch()
	if err != nil {
		return 0, nil, err
	}
	p, err := s.svc.UpdatePerson(withMeta(r, b.meta), personID, patch)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toPerson(p), nil
}

func (s *Server) personWrite(op func(context.Context, int64) error) handler {
	return func(r *http.Request) (int, any, error) {
		personID, err := id(r)
		if err != nil {
			return 0, nil, err
		}
		var b metaBody
		if err := decodeBody(r, &b, true); err != nil {
			return 0, nil, err
		}
		ctx := withMeta(r, b.meta)
		if err := op(ctx, personID); err != nil {
			return 0, nil, err
		}
		return s.person(ctx, http.StatusOK, personID)
	}
}
