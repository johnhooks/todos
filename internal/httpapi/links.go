package httpapi

import "net/http"

func (s *Server) addLink(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b addLinkBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	input, err := present(b.URL, "url")
	if err != nil {
		return 0, nil, err
	}
	l, err := s.svc.AddLink(withMeta(r, b.meta), issueID, input)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusCreated, toLink(l), nil
}

// removeLink names the link in its body: a ref holds / and #, which do not
// survive as a path segment.
func (s *Server) removeLink(r *http.Request) (int, any, error) {
	issueID, err := id(r)
	if err != nil {
		return 0, nil, err
	}
	var b removeLinkBody
	if err := decodeBody(r, &b, false); err != nil {
		return 0, nil, err
	}
	input, err := present(b.Link, "link")
	if err != nil {
		return 0, nil, err
	}
	l, err := s.svc.RemoveLink(withMeta(r, b.meta), issueID, input)
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, toLink(l), nil
}
