package httpapi

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// Server is the HTTP API over a store.Service. Each route runs one operation,
// so the store's rules and messages reach a client unchanged.
type Server struct {
	svc         store.Service
	version     func(context.Context) (int, error)
	mux         *http.ServeMux
	crossOrigin http.CrossOriginProtection
}

// NewServer builds the API over svc; version reads the schema version for
// the health check.
func NewServer(svc store.Service, version func(context.Context) (int, error)) *Server {
	s := &Server{svc: svc, version: version, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Mount serves h at pattern behind the same checks, body limit and request
// log as every route, so another protocol on this server is protected and
// logged the same way.
func (s *Server) Mount(pattern string, h http.Handler) { s.mux.Handle(pattern, h) }

// handler answers a request with a status and a body, or an error.
type handler func(r *http.Request) (int, any, error)

var methods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	// Limited with the server's own writer, which MaxBytesReader tells to
	// close the connection after a body too large; the recorder would hide it.
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	rec := &recorder{ResponseWriter: w, status: http.StatusOK}
	// The mux's own 404 and 405 answer in plain text, so a request no route
	// takes is answered here, in the error shape.
	_, route := s.mux.Handler(r)
	if !localHost(r.Host) {
		writeError(rec, errs.Forbidden, "Only a loopback Host is allowed until sign-in exists.", "host")
	} else if err := s.crossOrigin.Check(r); err != nil {
		writeError(rec, errs.Forbidden, "Cross-origin writes are not allowed.", "")
	} else if route == "" {
		s.miss(rec, r)
	} else {
		s.mux.ServeHTTP(rec, r)
	}
	// The route, never the path or query, which can hold names, titles and
	// search text. A mounted handler's own mux sets r.Pattern again, so after
	// serving it names the route that answered, such as a page's; a refused
	// request keeps the route found before the checks.
	if r.Pattern != "" {
		route = r.Pattern
	}
	if route == "" || catchAll[route] {
		route = "unmatched"
	}
	logging.LoggerFromContext(r.Context()).LogAttrs(r.Context(), slog.LevelInfo, "request",
		slog.String("method", r.Method), slog.String("route", route),
		slog.Int("status", rec.status), slog.Duration("duration", time.Since(start)))
}

// localHost rejects DNS names that could resolve to loopback through DNS
// rebinding. Only literal loopback addresses and localhost are accepted;
// forwarded host headers do not change this decision.
func localHost(host string) bool {
	u, err := url.Parse("http://" + host)
	return err == nil && u.Host == host && u.User == nil && u.Path == "" &&
		u.RawQuery == "" && u.Fragment == "" && IsLoopback(strings.ToLower(u.Hostname()))
}

// catchAll holds the patterns that take every method and say only that no
// route matched: the API's misses, and the pages mounted at "/", whose own
// miss is their mux's "/".
var catchAll = map[string]bool{"/": true, "/api/": true, "/healthz": true}

// miss answers 405, with the methods the path takes, when another method
// would match it, and 404 when none would.
func (s *Server) miss(w http.ResponseWriter, r *http.Request) {
	var allowed []string
	for _, m := range methods {
		probe := r.Clone(r.Context())
		probe.Method = m
		if _, route := s.mux.Handler(probe); route != "" && !catchAll[route] {
			allowed = append(allowed, m)
			// A GET route takes HEAD too.
			if m == http.MethodGet {
				allowed = append(allowed, http.MethodHead)
			}
		}
	}
	if len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		writeError(w, errs.MethodNotAllowed, fmt.Sprintf("%s is not allowed on %s.", r.Method, r.URL.Path), "")
		return
	}
	writeError(w, errs.NotFound, fmt.Sprintf("Nothing is at %s.", r.URL.Path), "")
}

func (s *Server) handle(pattern string, h handler) {
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		status, body, err := h(r)
		if err != nil {
			fail(w, r, err)
			return
		}
		if body == nil {
			w.WriteHeader(status)
			return
		}
		writeJSON(w, r, status, body)
	})
}

func (s *Server) routes() {
	// More specific than "/", so a miss under the API answers in the error
	// shape whatever is mounted there.
	s.mux.HandleFunc("/api/", s.miss)
	s.mux.HandleFunc("/healthz", s.miss)

	s.handle("GET /healthz", s.health)

	s.handle("GET /api/issues", s.listIssues)
	s.handle("POST /api/issues", s.addIssue)
	s.handle("GET /api/issues/{id}", s.getIssue)
	s.handle("PATCH /api/issues/{id}", s.updateIssue)
	s.handle("DELETE /api/issues/{id}", s.issueWrite(s.svc.DeleteIssue))
	s.handle("POST /api/issues/{id}/restore", s.issueWrite(s.svc.RestoreIssue))
	s.handle("POST /api/issues/{id}/purge", s.purge(s.svc.PurgeIssue))
	s.handle("GET /api/issues/{id}/history", s.issueHistory)

	s.handle("POST /api/issues/{id}/comments", s.addComment)
	s.handle("PATCH /api/comments/{id}", s.editComment)
	s.handle("DELETE /api/comments/{id}", s.commentWrite(s.svc.DeleteComment))
	s.handle("POST /api/comments/{id}/restore", s.commentWrite(s.svc.RestoreComment))
	s.handle("POST /api/comments/{id}/purge", s.purge(s.svc.PurgeComment))

	s.handle("PUT /api/issues/{id}/labels/{name}", s.labelWrite(s.svc.AddLabel))
	s.handle("DELETE /api/issues/{id}/labels/{name}", s.labelWrite(s.svc.RemoveLabel))
	s.handle("GET /api/labels", s.listLabels)

	s.handle("POST /api/issues/{id}/links", s.addLink)
	s.handle("DELETE /api/issues/{id}/links", s.removeLink)

	s.handle("POST /api/issues/{id}/relations", s.addRelation)
	s.handle("DELETE /api/issues/{id}/relations/{other}", s.removeRelation)

	s.handle("GET /api/projects", s.listProjects)
	s.handle("POST /api/projects", s.addProject)
	s.handle("GET /api/projects/named/{name}", s.projectByName)
	s.handle("GET /api/projects/{id}", s.getProject)
	s.handle("PATCH /api/projects/{id}", s.updateProject)
	s.handle("DELETE /api/projects/{id}", s.projectWrite(s.svc.DeleteProject))
	s.handle("POST /api/projects/{id}/restore", s.projectWrite(s.svc.RestoreProject))
	s.handle("POST /api/projects/{id}/purge", s.purge(s.svc.PurgeProject))

	s.handle("GET /api/people", s.listPeople)
	s.handle("POST /api/people", s.addPerson)
	s.handle("GET /api/people/named/{name}", s.personByName)
	s.handle("GET /api/people/{id}", s.getPerson)
	s.handle("PATCH /api/people/{id}", s.updatePerson)
	s.handle("DELETE /api/people/{id}", s.personWrite(s.svc.DeletePerson))
	s.handle("POST /api/people/{id}/restore", s.personWrite(s.svc.RestorePerson))
	s.handle("POST /api/people/{id}/purge", s.purge(s.svc.PurgePerson))

	s.handle("GET /api/history", s.history)
}

func (s *Server) health(r *http.Request) (int, any, error) {
	v, err := s.version(r.Context())
	if err != nil {
		return 0, nil, err
	}
	return http.StatusOK, map[string]any{"ok": true, "schema_version": v}, nil
}

// withMeta puts where a write came from and why on its context, for the store
// to check and record: the body's via, or api.
func withMeta(r *http.Request, m meta) context.Context {
	ctx := r.Context()
	via := "api"
	if m.Via.Set && !m.Via.Null {
		via = m.Via.Value
	}
	ctx = store.WithVia(ctx, via)
	if m.Reason.Set && !m.Reason.Null {
		ctx = store.WithReason(ctx, m.Reason.Value)
	}
	return ctx
}

func id(r *http.Request) (int64, error) { return pathID(r.PathValue("id"), "id") }

// view reads the view parameter. Any other parameter, or view given twice, is
// refused rather than ignored, as a body's unknown keys are.
func view(r *http.Request) (query.View, error) {
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return query.View{}, errs.Field("query", "The query is not valid.")
	}
	for key, values := range params {
		if key != "view" {
			return query.View{}, errs.Field(key, fmt.Sprintf("%s is not a parameter this route takes; give a view.", key))
		}
		if len(values) > 1 {
			return query.View{}, errs.Field("view", "The view is given more than once.")
		}
	}
	if !params.Has("view") {
		return query.View{}, nil
	}
	return query.ParseView([]byte(params.Get("view")))
}

// purge leaves nothing to read, so it answers 204.
func (s *Server) purge(op func(context.Context, int64) error) handler {
	return func(r *http.Request) (int, any, error) {
		recordID, err := id(r)
		if err != nil {
			return 0, nil, err
		}
		var b metaBody
		if err := decodeBody(r, &b, true); err != nil {
			return 0, nil, err
		}
		if err := op(withMeta(r, b.meta), recordID); err != nil {
			return 0, nil, err
		}
		return http.StatusNoContent, nil, nil
	}
}

// answerOptions write invalid UTF-8 as U+FFFD, as the command line's --json
// does, so a row stored before text was checked still reads.
var answerOptions = jsonv2.JoinOptions(jsonv2.Deterministic(true), jsontext.AllowInvalidUTF8(true))

func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	data, err := jsonv2.Marshal(body, answerOptions)
	if err != nil {
		fail(w, r, errs.Unexpected(fmt.Errorf("could not write the answer, %w", err)))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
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

func status(code errs.Code) int {
	if s, ok := statuses[errs.Kind(code)]; ok {
		return s
	}
	return http.StatusInternalServerError
}

// fail answers err in the error shape. An internal error's cause is logged and
// never sent.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	body := errorBodyOf(err)
	if body.Code == errs.Internal {
		logging.LoggerFromContext(r.Context()).LogAttrs(r.Context(), slog.LevelError, "request failed",
			slog.String("route", r.Pattern), slog.Any("err", err))
	}
	writeErrorBody(w, status(body.Code), body)
}

func errorBodyOf(err error) errorBody {
	code, msg := errs.Public(err)
	body := errorBody{Code: code, Message: msg, Field: errs.FieldOf(err)}
	var fe *query.FilterError
	if errors.As(err, &fe) {
		body.Filter = &filterJSON{Index: fe.Index, Detail: fe.Detail}
	}
	return body
}

// errorBody is the error shape. filter is set for an error about one filter
// of a view, so a client that built the view from its own inputs, as the
// command line builds one from its flags, can name the input.
type errorBody struct {
	Code    errs.Code   `json:"code"`
	Message string      `json:"message"`
	Field   string      `json:"field,omitempty"`
	Filter  *filterJSON `json:"filter,omitempty"`
}

type filterJSON struct {
	Index  int    `json:"index"`
	Detail string `json:"detail"`
}

func writeError(w http.ResponseWriter, code errs.Code, msg, field string) {
	writeErrorBody(w, status(code), errorBody{Code: code, Message: msg, Field: field})
}

func writeErrorBody(w http.ResponseWriter, status int, body errorBody) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(marshalError(body), '\n'))
}

func marshalError(body errorBody) []byte {
	// It cannot fail: the fields are strings and a number, and invalid UTF-8,
	// which a message can echo from the path, is written as U+FFFD.
	data, _ := jsonv2.Marshal(struct {
		Error errorBody `json:"error"`
	}{body}, answerOptions)
	return data
}

// recorder keeps the status a handler wrote, for the request log.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Unwrap lets http.ResponseController reach the writer underneath.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
