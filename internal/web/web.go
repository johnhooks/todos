// Package web is the pages todos serve serves to a browser: plain HTML over
// the same service as the command line, the HTTP API and MCP.
package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"todos/internal/logging"
	"todos/internal/store"
)

//go:embed templates assets
var embedded embed.FS

// Each page's set is parsed at package start, so a broken template fails
// every test rather than a request. The parts, by atomic level, are parsed
// with the layout, so any page can draw any of them.
var (
	layout     = template.Must(template.ParseFS(embedded, "templates/layout.html", "templates/atoms/*.html", "templates/molecules/*.html", "templates/organisms/*.html"))
	errorPage  = page("error.html")
	todayPage  = page("today.html")
	designPage = page("design.html")
	assets     = must(fs.Sub(embedded, "assets"))
)

// page is the layout and the parts with one page's blocks.
func page(name string) *template.Template {
	return template.Must(template.Must(layout.Clone()).ParseFS(embedded, "templates/pages/"+name))
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// policy lets a page load only the server's own stylesheet. base-uri,
// form-action and frame-ancestors do not fall back to default-src, so each
// is named.
const policy = "default-src 'none'; style-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// experimentPolicy is policy with inline styles allowed, for experiments only.
// An experiment keeps its styles in its one file and shows no stored text,
// which is what inline styles would put at risk on any other page.
const experimentPolicy = "default-src 'none'; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

var methods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

type pages struct {
	svc         store.Service
	now         func() time.Time
	mux         *http.ServeMux
	experiments []experiment
}

// New returns the pages over svc. now is the app's clock, which says what
// day today is.
func New(svc store.Service, now func() time.Time) http.Handler {
	p := &pages{svc: svc, now: now, mux: http.NewServeMux(), experiments: experiments}
	p.mux.HandleFunc("/", p.miss)
	p.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/today", http.StatusFound)
	})
	p.mux.HandleFunc("GET /today", p.today)
	p.mux.HandleFunc("GET /design", p.design)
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
	render(w, r, http.StatusMethodNotAllowed, errorPage, problem{
		Title:   "Method not allowed",
		Message: fmt.Sprintf("%s is not allowed on %s.", r.Method, r.URL.Path),
	})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusNotFound, errorPage, problem{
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

// problem is what error.html shows.
type problem struct {
	Title   string
	Message string
}

// bar is what a panel's bar shows: its name, and a day and a count when set.
type bar struct {
	Name  string
	Day   string
	Count string
}

// render writes the page only once it has rendered whole, so a template that
// fails answers a clean 500 instead of half a page.
func render(w http.ResponseWriter, r *http.Request, status int, t *template.Template, data any) {
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		fail(w, r, fmt.Errorf("could not render the page, %w", err))
		return
	}
	write(w, status, policy, b.Bytes())
}

// fail answers an unexpected error. Its cause is logged and never shown.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	logging.LoggerFromContext(r.Context()).LogAttrs(r.Context(), slog.LevelError, "page failed",
		slog.String("route", r.Pattern), slog.Any("err", err))
	var b bytes.Buffer
	// It cannot fail: the error page shows only strings.
	_ = errorPage.Execute(&b, problem{
		Title:   "Something went wrong",
		Message: "The detail is in the server's log.",
	})
	write(w, http.StatusInternalServerError, policy, b.Bytes())
}

func write(w http.ResponseWriter, status int, csp string, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", csp)
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
