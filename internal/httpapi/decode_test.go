package httpapi

import (
	jsonv2 "encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todos/internal/errs"
)

func decode(t *testing.T, body string, v any, optional bool) error {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	r.Body = http.MaxBytesReader(httptest.NewRecorder(), r.Body, maxBody)
	return decodeBody(r, v, optional)
}

func TestBodyRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		body      string
		into      func() any
		wantField string
		wantMsg   string
	}{
		{"repeated key", `{"title":"a","title":"b"}`, func() any { return &newIssueBody{} }, "title", `The body gives "title" more than once.`},
		{"wrong type", `{"title":"a","project_id":"1"}`, func() any { return &newIssueBody{} }, "project_id", "project_id must be a whole number."},
		{"wrong type in a list", `{"title":"a","links":["x",3]}`, func() any { return &newIssueBody{} }, "links", "links[1] must be a string."},
		{"wrong type in a patch", `{"notes":5}`, func() any { return &issuePatchBody{} }, "notes", "notes must be a string."},
		{"not an object", `["title"]`, func() any { return &newIssueBody{} }, "body", "The body must be a JSON object."},
		{"null for the whole body", ` null `, func() any { return &issuePatchBody{} }, "body", "The body must be a JSON object."},
		{"not JSON", `{"title":`, func() any { return &newIssueBody{} }, "body", ""},
		{"empty body where one is needed", ``, func() any { return &newIssueBody{} }, "body", "The body must be a JSON object."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := decode(t, tt.body, tt.into(), false)
			if !errors.Is(err, errs.Invalid) {
				t.Fatalf("error = %v, want invalid", err)
			}
			if got := errs.FieldOf(err); got != tt.wantField {
				t.Errorf("field = %q, want %q", got, tt.wantField)
			}
			if _, msg := errs.Public(err); tt.wantMsg != "" && msg != tt.wantMsg {
				t.Errorf("message = %q, want %q", msg, tt.wantMsg)
			}
		})
	}
}

func TestNullForRequiredFields(t *testing.T) {
	t.Parallel()
	for body, field := range map[string]string{`{"title":null}`: "title", `{"status":null}`: "status"} {
		var b issuePatchBody
		if err := decode(t, body, &b, false); err != nil {
			t.Fatal(err)
		}
		_, err := b.patch()
		if !errors.Is(err, errs.Invalid) || errs.FieldOf(err) != field {
			t.Errorf("%s: error = %v, want invalid naming %s", body, err, field)
		}
	}
	for body, field := range map[string]string{`{"name":null}`: "name", `{"status":null}`: "status"} {
		var b projectPatchBody
		if err := decode(t, body, &b, false); err != nil {
			t.Fatal(err)
		}
		if _, err := b.patch(); errs.FieldOf(err) != field {
			t.Errorf("%s: error = %v, want invalid naming %s", body, err, field)
		}
	}
}

// TestBodiesAsSent checks an unchanged field is left out, since null would clear it and wipe notes.
func TestBodiesAsSent(t *testing.T) {
	t.Parallel()
	data, err := jsonv2.Marshal(issuePatchBody{})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{}` {
		t.Errorf("an empty patch sent %s, want {}", data)
	}
}
