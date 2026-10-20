package httpapi

import (
	jsonv2 "encoding/json/v2"

	"todos/internal/query"
	"todos/internal/store"
)

// The encoders write what the API answers, so MCP, mounted beside it, sends
// the same JSON for the same read.

// EncodeIssue writes an issue with its connections, as GET /api/issues/{id}
// answers it.
func EncodeIssue(d store.IssueDetail) ([]byte, error) {
	return jsonv2.Marshal(toDetail(d), answerOptions)
}

// EncodeIssues writes a page of issues, as GET /api/issues answers it.
func EncodeIssues(p query.Page[store.Issue]) ([]byte, error) {
	return jsonv2.Marshal(toPage(p, toIssue), answerOptions)
}

// EncodeError writes err in the error shape, without an internal error's
// cause.
func EncodeError(err error) []byte { return marshalError(errorBodyOf(err)) }
