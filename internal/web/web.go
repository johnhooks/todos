// Package web is the pages todos serve serves to a browser: plain HTML over
// the same service as the command line, the HTTP API and MCP.
package web

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/store"
)

//go:embed assets
var embedded embed.FS

var assets = must(fs.Sub(embedded, "assets"))

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// policy lets a page load only the server's own stylesheet and script, and the
// script read the server's own text. base-uri, form-action and frame-ancestors
// do not fall back to default-src, so each is named.
const policy = "default-src 'none'; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// experimentPolicy is policy without the script and with inline styles allowed,
// for experiments only.
// An experiment keeps its styles in its one file and shows no stored text,
// which is what inline styles would put at risk on any other page.
const experimentPolicy = "default-src 'none'; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

var methods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

type pages struct {
	svc         store.Service
	prefs       store.Preferences
	now         func() time.Time
	mux         *http.ServeMux
	experiments []experiment
}

// New returns the pages over svc, keeping how each view was last set up in
// prefs. now is the app's clock, which says what day today is.
func New(svc store.Service, prefs store.Preferences, now func() time.Time) http.Handler {
	p := &pages{svc: svc, prefs: prefs, now: now, mux: http.NewServeMux(), experiments: experiments}
	p.mux.HandleFunc("/", p.miss)
	p.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/today", http.StatusFound)
	})
	p.mux.HandleFunc("GET /today", p.today)
	p.mux.HandleFunc("GET /backlog", p.workList)
	p.mux.HandleFunc("GET /someday", p.workList)
	p.mux.HandleFunc("GET /issues", p.workList)
	p.mux.HandleFunc("GET /issues/{id}", p.issuePage)
	p.mux.HandleFunc("GET /issues/{id}/panel", p.selectIssue)
	p.mux.HandleFunc("GET /issues/{id}/context", p.issueContext)
	p.mux.HandleFunc("POST /issues/{id}/pick", p.pick)
	p.mux.HandleFunc("POST /issues/{id}/unpick", p.unpick)
	p.mux.HandleFunc("POST /issues/{id}/priority", p.setPriority)
	p.mux.HandleFunc("POST /issues/{id}/status", p.setStatus)
	p.mux.HandleFunc("GET /issues/{id}/confirm", p.issueConfirm)
	p.mux.HandleFunc("POST /panel", p.setPanel)
	p.mux.HandleFunc("GET /design", p.design)
	p.mux.HandleFunc("GET /design/confirm", p.designConfirm)
	p.mux.HandleFunc("GET /design/experiments/{name}", p.experiment)
	p.mux.HandleFunc("GET /assets/{name}", asset)
	return p
}

// ServeHTTP hands the mux r itself, never a copy such as r.WithContext: the
// mux sets r.Pattern to the page's route, which the server reads after
// serving for its request log, and a copy would take the route with it.
func (p *pages) ServeHTTP(w http.ResponseWriter, r *http.Request) { p.mux.ServeHTTP(w, r) }

// miss answers 405, with the methods the path takes, when another method has
// a page there, and 404 when none has. It skips "/", itself, which takes
// every method.
func (p *pages) miss(w http.ResponseWriter, r *http.Request) {
	var allowed []string
	for _, m := range methods {
		probe := r.Clone(r.Context())
		probe.Method = m
		if _, route := p.mux.Handler(probe); route != "/" {
			allowed = append(allowed, m)
			// A GET route takes HEAD too.
			if m == http.MethodGet {
				allowed = append(allowed, http.MethodHead)
			}
		}
	}
	if len(allowed) == 0 {
		notFound(w, r)
		return
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	problemPage(w, r, http.StatusMethodNotAllowed, problemData{
		Title:   "Method not allowed",
		Message: fmt.Sprintf("%s is not allowed on %s.", r.Method, r.URL.Path),
	})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	problemPage(w, r, http.StatusNotFound, problemData{
		Title:   "Not found",
		Message: fmt.Sprintf("Nothing is at %s.", r.URL.Path),
	})
}

// asset serves a file from assets/. A directory is the pages' 404 too, as
// ServeFileFS would list it.
func asset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if info, err := fs.Stat(assets, name); err != nil || info.IsDir() {
		notFound(w, r)
		return
	}
	http.ServeFileFS(w, r, assets, name)
}

// problemData is what the error page shows.
type problemData struct {
	Title   string
	Message string
}

// barData is what a panel's bar shows: its name, and a day and a count when
// set.
type barData struct {
	Name  string
	Day   string
	Count string
}

// announcement is the bar read aloud: its name and count, not its date.
func (b barData) announcement() string {
	if b.Count == "" {
		return b.Name
	}
	return b.Name + ", " + b.Count
}

// render writes the page only once it has rendered whole, so a part that
// fails answers a clean 500 instead of half a page.
func render(w http.ResponseWriter, r *http.Request, status int, page templ.Component) {
	var b bytes.Buffer
	if err := page.Render(renderContext(r), &b); err != nil {
		fail(w, r, fmt.Errorf("could not render the page, %w", err))
		return
	}
	write(w, status, policy, b.Bytes())
}

// renderContext is r's context without its cancellation. Every part checks
// its context before drawing, but a page renders into a buffer in moments, so
// a client gone meanwhile is no failure to log.
func renderContext(r *http.Request) context.Context { return context.WithoutCancel(r.Context()) }

// fail answers an unexpected error. Its cause is logged and never shown.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	logging.LoggerFromContext(r.Context()).LogAttrs(r.Context(), slog.LevelError, "page failed",
		slog.String("route", r.Pattern), slog.Any("err", err))
	var b bytes.Buffer
	// It cannot fail: the error page shows only strings, into a buffer.
	_ = problemComponent(r, problemData{
		Title:   "Something went wrong",
		Message: "The detail is in the server's log.",
	}).Render(renderContext(r), &b)
	write(w, http.StatusInternalServerError, policy, b.Bytes())
}

// refuse answers a refusal as a problem page with the status its code's kind
// sets, as the API does. The issue in the path missing or deleted is the
// pages' not-found, since no page shows a deleted issue; an internal error is
// fail's.
func refuse(w http.ResponseWriter, r *http.Request, title string, err error) {
	code, message := errs.Public(err)
	field := errs.FieldOf(err)
	switch {
	case code == errs.Internal:
		fail(w, r, err)
	case field == "" && (code == errs.IssueNotFound || code == errs.IssueDeleted):
		notFound(w, r)
	default:
		if field != "" {
			message = field + ": " + message
		}
		problemPage(w, r, errs.Status(code), problemData{Title: title, Message: message})
	}
}

// problemPage answers an error as a page, or as the problem section alone to
// a request htmx made, so a swap shows the message where the list was.
func problemPage(w http.ResponseWriter, r *http.Request, status int, p problemData) {
	render(w, r, status, problemComponent(r, p))
}

func problemComponent(r *http.Request, p problemData) templ.Component {
	if fragmentRequest(r) {
		return problemFragment(p)
	}
	return errorPage(p)
}

// fragmentRequest reports whether htmx made r, which asks for a panel, not a
// page. Responses to it differ, and to one for the issue panel alone, so write
// marks every answer Vary on both.
func fragmentRequest(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

func write(w http.ResponseWriter, status int, csp string, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", csp)
	w.Header().Add("Vary", "HX-Request, HX-Target")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
