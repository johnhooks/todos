package web

import (
	"net/http"
	"strings"
)

// viewKey is the preference a view's state is kept under.
func viewKey(at view) string { return "view:" + at.Path }

// saved is the set's state as a view's preference: every parameter but the
// search, the page and the opened issue, which are passing, with sorted keys as the links write
// them, so an equal state is an equal string and the defaults are empty.
func (f filterSet) saved() string {
	q := f.params()
	delete(q, "q")
	delete(q, "page")
	delete(q, "issue")
	return strings.TrimPrefix(encode(q), "?")
}

// remember saves the view's state when the request is a choice made with the
// header's controls; an action's redirect back to the view, a page load and a
// link are not. A failed write is the store's to log: saving never changes the
// answer.
func (p *pages) remember(r *http.Request, at view, f filterSet) {
	if !fragmentRequest(r) || r.Header.Get("Todos-View-Choice") != "true" {
		return
	}
	_ = p.prefs.SetPreference(r.Context(), viewKey(at), f.saved())
}

// restore redirects a page load of the view's bare path to its saved state,
// and reports whether it answered. Any query at all, even an empty one, is a
// link and shows what it names. A saved state that no longer reads is removed,
// and the view shows its defaults.
func (p *pages) restore(w http.ResponseWriter, r *http.Request, at view) bool {
	if fragmentRequest(r) || r.URL.RawQuery != "" || r.URL.ForceQuery {
		return false
	}
	value, ok, err := p.prefs.Preference(r.Context(), viewKey(at))
	if err != nil || !ok {
		return false
	}
	f, err := parseFilters(value, at)
	if err != nil {
		_ = p.prefs.SetPreference(r.Context(), viewKey(at), "")
		return false
	}
	state := f.saved()
	if state == "" {
		return false
	}
	http.Redirect(w, r, at.Path+"?"+state, http.StatusFound)
	return true
}
