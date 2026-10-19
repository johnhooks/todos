package httpapi

import (
	"context"
	"net/http"
)

func (s *Server) project(ctx context.Context, status int, projectID int64) (int, any, error) {
	p, err := s.svc.GetProject(ctx, projectID)
	if err != nil {
		return 0, nil, err
	}
	return status, toProject(p), nil
}

func (s *Server) listProjects(r *http.Request) (int, any, error) {
	v, err := view(r)
	if err != nil {
		return 0, nil, err
	}
	p, err := s.svc.ListProjects(r.Context(), v)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toPage(p, toProject), nil
}

func (s *Server) addProject(r *http.Request) (int, any, error) {
	var b newProjectBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	in, err := b.project()
	if err != nil {
		return 0, nil, err
	}
	p, err := s.svc.CreateProject(withMeta(r, b.meta), in)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, toProject(p), nil
}

func (s *Server) projectByName(r *http.Request) (int, any, error) {
	p, err := s.svc.ProjectByName(r.Context(), r.PathValue("name"))
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toProject(p), nil
}

func (s *Server) getProject(r *http.Request) (int, any, error) {
	projectID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	return s.project(r.Context(), http.StatusOK, projectID)
}

func (s *Server) updateProject(r *http.Request) (int, any, error) {
	projectID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b projectPatchBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	patch, err := b.patch()
	if err != nil {
		return 0, nil, err
	}
	p, err := s.svc.UpdateProject(withMeta(r, b.meta), projectID, patch)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toProject(p), nil
}

func (s *Server) projectWrite(op func(context.Context, int64) error) handler {
	return func(r *http.Request) (int, any, error) {
		projectID, err := id(r)
		if err != nil {
			return 0, nil, err
		}
		var b metaBody
		if err := decodeBody(r, &b, true); err != nil {
			return 0, nil, err
		}
		ctx := withMeta(r, b.meta)
		if err := op(ctx, projectID); err != nil {
			return 0, nil, err
		}
		return s.project(ctx, http.StatusOK, projectID)
	}
}
