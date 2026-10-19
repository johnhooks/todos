package httpapi

import (
	"context"
	jsonv2 "encoding/json/v2"
	"net/http/httptest"
	"strings"
	"testing"

	"todos/internal/query"
)

func TestLocalRequestProtection(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, host, origin, site, method string
		want                             int
	}{
		{"cli", "127.0.0.1:8090", "", "", "POST", 201},
		{"localhost", "localhost:8090", "", "", "POST", 201},
		{"ipv6", "[::1]:8090", "", "", "POST", 201},
		{"localhost without port", "localhost", "", "", "POST", 201},
		{"ipv6 without port", "[::1]", "", "", "POST", 201},
		{"malformed host", "localhost:bad", "", "", "POST", 403},
		{"same origin", "127.0.0.1:8090", "http://127.0.0.1:8090", "same-origin", "POST", 201},
		{"origin fallback", "localhost:8090", "http://localhost:8090", "", "POST", 201},
		{"cross origin", "127.0.0.1:8090", "https://untrusted.example", "cross-site", "POST", 403},
		{"origin only", "127.0.0.1:8090", "https://untrusted.example", "", "POST", 403},
		{"null origin", "localhost:8090", "null", "", "POST", 403},
		{"different port", "localhost:8090", "http://localhost:8091", "", "POST", 403},
		{"same site is not same origin", "localhost:8090", "", "same-site", "POST", 403},
		{"untrusted host write", "untrusted.example:8090", "", "same-origin", "POST", 403},
		{"untrusted host read", "untrusted.example:8090", "", "same-origin", "GET", 403},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := newAPI(t)
			r := httptest.NewRequest(tt.method, "http://127.0.0.1:8090/api/issues", strings.NewReader(`{"title":"probe"}`))
			r.Host = tt.host
			// Forwarded headers cannot override the Host check.
			r.Header.Set("X-Forwarded-Host", "localhost:8090")
			r.Header.Set("Origin", tt.origin)
			r.Header.Set("Sec-Fetch-Site", tt.site)
			r.Header.Set("Content-Type", "text/plain")
			w := httptest.NewRecorder()
			a.srv.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Errorf("status=%d body=%s, want %d", w.Code, w.Body, tt.want)
			}
			if tt.want == 403 {
				var body struct {
					Error errorBody `json:"error"`
				}
				if err := jsonv2.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Error.Code != "invalid" {
					t.Errorf("error shape=%s, %v", w.Body, err)
				}
				p, err := a.st.ListIssues(context.Background(), query.View{})
				if err != nil || p.Total != 0 {
					t.Errorf("rejected request wrote data: %+v %v", p, err)
				}
			}
		})
	}
}

func TestCrossOriginPurge(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	id := a.add(`{"title":"keep"}`)
	a.do("DELETE", "/api/issues/"+itoa(id), "")
	r := httptest.NewRequest("POST", "http://localhost:8090/api/issues/"+itoa(id)+"/purge", nil)
	r.Header.Set("Origin", "https://untrusted.example")
	w := httptest.NewRecorder()
	a.srv.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Errorf("purge status=%d, want 403", w.Code)
	}
	if _, err := a.st.GetIssue(context.Background(), id); err != nil {
		t.Errorf("issue was purged: %v", err)
	}
}
