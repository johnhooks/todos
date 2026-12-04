package httpapi

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"

	"todos/internal/errs"
	"todos/internal/store"
)

// maxBody bounds a request body; nothing the API takes comes near it.
const maxBody = 1 << 20

// decodeBody reads r's body into v. Unknown keys, a key given twice and a
// value of the wrong type are refused, naming the key, as views are, so a
// typo or a second value never slips through as a smaller change. An absent
// body is an empty object when optional. ServeHTTP limits the body to
// maxBody.
func decodeBody(r *http.Request, v any, optional bool) error {
	data, err := io.ReadAll(r.Body)
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return errs.New(errs.TooLarge, fmt.Sprintf("The body is larger than %d bytes.", maxBody))
	}
	if err != nil {
		return errs.Unexpected(fmt.Errorf("could not read the body, %w", err))
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" && optional {
		return nil
	}
	// Unmarshal reads null as nothing to change, so it is refused here.
	if trimmed == "" || trimmed == "null" {
		return errs.Field("body", "The body must be a JSON object.")
	}
	return bodyError(jsonv2.Unmarshal(data, v, jsonv2.RejectUnknownMembers(true)))
}

func bodyError(err error) error {
	if err == nil {
		return nil
	}
	var sem *jsonv2.SemanticError
	var syn *jsontext.SyntacticError
	switch {
	case errors.As(err, &syn) && errors.Is(err, jsontext.ErrDuplicateName):
		key, path := keyOf(syn.JSONPointer)
		return errs.Field(key, fmt.Sprintf("The body gives %q more than once.", path))
	case errors.As(err, &syn):
		return errs.Field("body", fmt.Sprintf("The body is not valid JSON at byte %d.", syn.ByteOffset+1))
	case errors.As(err, &sem) && errors.Is(err, jsonv2.ErrUnknownName):
		key, _ := keyOf(sem.JSONPointer)
		return errs.Field(key, fmt.Sprintf("%s is not a field this route takes.", key))
	case errors.As(err, &sem):
		key, path := keyOf(sem.JSONPointer)
		if key == "" {
			return errs.Field("body", "The body must be a JSON object.")
		}
		return errs.Field(key, fmt.Sprintf("%s must be %s.", path, kindName(sem.GoType)))
	}
	return errs.Field("body", "The body is not valid JSON.")
}

// keyOf returns the body key a JSON pointer starts at, and the pointer
// written as a path, such as links[1].
func keyOf(p jsontext.Pointer) (key, path string) {
	var b strings.Builder
	for tok := range p.Tokens() {
		if key == "" {
			key = tok
			b.WriteString(tok)
			continue
		}
		if _, err := strconv.Atoi(tok); err == nil {
			b.WriteString("[" + tok + "]")
			continue
		}
		b.WriteString("." + tok)
	}
	return key, b.String()
}

func kindName(t reflect.Type) string {
	if t == nil {
		return "another type"
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Int, reflect.Int64:
		return "a whole number"
	case reflect.Slice:
		return "a list"
	case reflect.Struct, reflect.Pointer:
		return "an object"
	}
	return "another type"
}

// optional is a body field that can be absent, null or a value. Patches need
// all three: absent leaves a field alone and null clears it.
type optional[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// MarshalJSONTo writes null for a cleared field. An absent one is left out by
// the omitzero option every optional field carries.
func (o optional[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if o.Null || !o.Set {
		return enc.WriteToken(jsontext.Null)
	}
	return jsonv2.MarshalEncode(enc, o.Value)
}

func (o *optional[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	o.Set = true
	if dec.PeekKind() == 'n' {
		_, err := dec.ReadToken()
		o.Null = true
		return err
	}
	return jsonv2.UnmarshalDecode(dec, &o.Value)
}

// orClear returns a patch field: nil when absent, clear when null, and the
// value otherwise.
func (o optional[T]) orClear(clear T) *T {
	switch {
	case !o.Set:
		return nil
	case o.Null:
		return &clear
	}
	return &o.Value
}

// some is a field set to v, for a client building a body.
func some[T any](v T) optional[T] { return optional[T]{Set: true, Value: v} }

// given is a patch field from a store patch: absent when nil.
func given[T any](p *T) optional[T] {
	if p == nil {
		return optional[T]{}
	}
	return some(*p)
}

// required refuses null for a field that cannot be cleared, and returns the
// field for a patch: nil when absent.
func required[T any](o optional[T], key string) (*T, error) {
	if o.Null {
		return nil, errs.Field(key, fmt.Sprintf("%s cannot be null; it cannot be cleared.", key))
	}
	if !o.Set {
		return nil, nil
	}
	return &o.Value, nil
}

// flag reads today, where false takes the issue out, so null is refused
// rather than read as clearing.
func flag(o optional[bool], key string) (*bool, error) {
	if o.Null {
		return nil, errs.Field(key, fmt.Sprintf("%s cannot be null; give true or false.", key))
	}
	if !o.Set {
		return nil, nil
	}
	return &o.Value, nil
}

// present returns a field a route needs, refusing it absent or null.
func present[T any](o optional[T], key string) (T, error) {
	if !o.Set || o.Null {
		var zero T
		return zero, errs.Field(key, fmt.Sprintf("%s is required.", key))
	}
	return o.Value, nil
}

// meta is where a write came from and why, which every write takes.
type meta struct {
	Via    optional[string] `json:"via,omitzero"`
	Reason optional[string] `json:"reason,omitzero"`
}

type newIssueBody struct {
	meta         `json:",inline"`
	Title        string             `json:"title"`
	Notes        string             `json:"notes,omitzero"`
	Status       optional[string]   `json:"status,omitzero"`
	Priority     string             `json:"priority,omitzero"`
	WaitingOn    []int64            `json:"waiting_on,omitzero"`
	OwedTo       []int64            `json:"owed_to,omitzero"`
	DueOn        string             `json:"due_on,omitzero"`
	SnoozedUntil string             `json:"snoozed_until,omitzero"`
	Today        optional[bool]     `json:"today,omitzero"`
	Source       string             `json:"source,omitzero"`
	ParentID     int64              `json:"parent_id,omitzero"`
	ProjectID    optional[int64]    `json:"project_id,omitzero"`
	Links        []string           `json:"links,omitzero"`
	Labels       optional[[]string] `json:"labels,omitzero"`
}

// issue reads a new issue. Without project_id a sub-issue takes its
// parent's project; null names none.
func (b newIssueBody) issue() (store.NewIssue, error) {
	if b.Status.Null {
		return store.NewIssue{}, errs.Field("status", "status cannot be null; leave it out for the default.")
	}
	today, err := flag(b.Today, "today")
	if err != nil {
		return store.NewIssue{}, err
	}
	labels, err := labelList(b.Labels, "labels")
	if err != nil {
		return store.NewIssue{}, err
	}
	in := store.NewIssue{
		Title: b.Title, Notes: b.Notes, Status: store.Status(b.Status.Value), Priority: store.Priority(b.Priority),
		WaitingOn: b.WaitingOn, OwedTo: b.OwedTo, DueOn: b.DueOn, SnoozedUntil: b.SnoozedUntil,
		Today:  today != nil && *today,
		Source: b.Source, ParentID: b.ParentID, Links: b.Links, Labels: labels,
	}
	in.ProjectID = b.ProjectID.orClear(0)
	return in, nil
}

type issuePatchBody struct {
	meta         `json:",inline"`
	Title        optional[string]   `json:"title,omitzero"`
	Notes        optional[string]   `json:"notes,omitzero"`
	Status       optional[string]   `json:"status,omitzero"`
	Priority     optional[string]   `json:"priority,omitzero"`
	WaitingOn    optional[[]int64]  `json:"waiting_on,omitzero"`
	OwedTo       optional[[]int64]  `json:"owed_to,omitzero"`
	DueOn        optional[string]   `json:"due_on,omitzero"`
	SnoozedUntil optional[string]   `json:"snoozed_until,omitzero"`
	Today        optional[bool]     `json:"today,omitzero"`
	ParentID     optional[int64]    `json:"parent_id,omitzero"`
	ProjectID    optional[int64]    `json:"project_id,omitzero"`
	IfRevision   optional[int64]    `json:"if_revision,omitzero"`
	Comment      optional[string]   `json:"comment,omitzero"`
	AddLabels    optional[[]string] `json:"add_labels,omitzero"`
	RemoveLabels optional[[]string] `json:"remove_labels,omitzero"`
}

// labelList reads a list of label names, which can be empty but not null:
// there is nothing to clear, so null is a mistake worth naming.
func labelList(o optional[[]string], key string) ([]string, error) {
	v, err := required(o, key)
	if err != nil || v == nil {
		return nil, err
	}
	return *v, nil
}

func (b issuePatchBody) patch() (store.IssuePatch, error) {
	title, err := required(b.Title, "title")
	if err != nil {
		return store.IssuePatch{}, err
	}
	status, err := required(b.Status, "status")
	if err != nil {
		return store.IssuePatch{}, err
	}
	today, err := flag(b.Today, "today")
	if err != nil {
		return store.IssuePatch{}, err
	}
	comment, err := required(b.Comment, "comment")
	if err != nil {
		return store.IssuePatch{}, err
	}
	add, err := labelList(b.AddLabels, "add_labels")
	if err != nil {
		return store.IssuePatch{}, err
	}
	remove, err := labelList(b.RemoveLabels, "remove_labels")
	if err != nil {
		return store.IssuePatch{}, err
	}
	p := store.IssuePatch{
		AddLabels: add, RemoveLabels: remove,
		Title: title, Notes: b.Notes.orClear(""), Comment: comment,
		WaitingOn: b.WaitingOn.orClear([]int64{}), OwedTo: b.OwedTo.orClear([]int64{}),
		DueOn: b.DueOn.orClear(""), SnoozedUntil: b.SnoozedUntil.orClear(""), Today: today,
		ParentID: b.ParentID.orClear(0), ProjectID: b.ProjectID.orClear(0),
	}
	if status != nil {
		s := store.Status(*status)
		p.Status = &s
	}
	if pri := b.Priority.orClear(string(store.PriorityNone)); pri != nil {
		v := store.Priority(*pri)
		p.Priority = &v
	}
	if b.IfRevision.Set {
		if b.IfRevision.Null {
			return store.IssuePatch{}, errs.Field("if_revision", "if_revision must be a positive integer.")
		}
		if err := store.CheckRevision(b.IfRevision.Value); err != nil {
			return store.IssuePatch{}, err
		}
		p.IfRevision = &b.IfRevision.Value
	}
	return p, nil
}

type newProjectBody struct {
	meta        `json:",inline"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitzero"`
	Status      optional[string] `json:"status,omitzero"`
	TargetOn    string           `json:"target_on,omitzero"`
}

func (b newProjectBody) project() (store.NewProject, error) {
	if b.Status.Null {
		return store.NewProject{}, errs.Field("status", "status cannot be null; leave it out for the default.")
	}
	return store.NewProject{Name: b.Name, Description: b.Description, Status: store.ProjectStatus(b.Status.Value), TargetOn: b.TargetOn}, nil
}

type projectPatchBody struct {
	meta        `json:",inline"`
	Name        optional[string] `json:"name,omitzero"`
	Description optional[string] `json:"description,omitzero"`
	Status      optional[string] `json:"status,omitzero"`
	TargetOn    optional[string] `json:"target_on,omitzero"`
}

func (b projectPatchBody) patch() (store.ProjectPatch, error) {
	name, err := required(b.Name, "name")
	if err != nil {
		return store.ProjectPatch{}, err
	}
	status, err := required(b.Status, "status")
	if err != nil {
		return store.ProjectPatch{}, err
	}
	p := store.ProjectPatch{Name: name, Description: b.Description.orClear(""), TargetOn: b.TargetOn.orClear("")}
	if status != nil {
		s := store.ProjectStatus(*status)
		p.Status = &s
	}
	return p, nil
}

type newPersonBody struct {
	meta         `json:",inline"`
	Name         string   `json:"name"`
	Email        []string `json:"email,omitzero"`
	GitHub       []string `json:"github,omitzero"`
	LinearID     []string `json:"linear_id,omitzero"`
	SlackID      []string `json:"slack_id,omitzero"`
	Notes        string   `json:"notes,omitzero"`
	PrivateNotes string   `json:"private_notes,omitzero"`
}

func (b newPersonBody) person() store.NewPerson {
	return store.NewPerson{Name: b.Name, Emails: b.Email, GitHubLogins: b.GitHub, LinearIDs: b.LinearID, SlackIDs: b.SlackID,
		Notes: b.Notes, PrivateNotes: b.PrivateNotes}
}

type personPatchBody struct {
	meta         `json:",inline"`
	Name         optional[string]   `json:"name,omitzero"`
	Email        optional[[]string] `json:"email,omitzero"`
	GitHub       optional[[]string] `json:"github,omitzero"`
	LinearID     optional[[]string] `json:"linear_id,omitzero"`
	SlackID      optional[[]string] `json:"slack_id,omitzero"`
	Notes        optional[string]   `json:"notes,omitzero"`
	PrivateNotes optional[string]   `json:"private_notes,omitzero"`
	IfRevision   optional[int64]    `json:"if_revision,omitzero"`
}

func (b personPatchBody) patch() (store.PersonPatch, error) {
	name, err := required(b.Name, "name")
	if err != nil {
		return store.PersonPatch{}, err
	}
	p := store.PersonPatch{
		Name: name, Emails: b.Email.orClear([]string{}), GitHubLogins: b.GitHub.orClear([]string{}),
		LinearIDs: b.LinearID.orClear([]string{}), SlackIDs: b.SlackID.orClear([]string{}), Notes: b.Notes.orClear(""),
		PrivateNotes: b.PrivateNotes.orClear(""),
	}
	if b.IfRevision.Set {
		if b.IfRevision.Null {
			return store.PersonPatch{}, errs.Field("if_revision", "if_revision must be a positive integer.")
		}
		if err := store.CheckRevision(b.IfRevision.Value); err != nil {
			return store.PersonPatch{}, err
		}
		p.IfRevision = &b.IfRevision.Value
	}
	return p, nil
}

type commentBody struct {
	meta `json:",inline"`
	Body optional[string] `json:"body,omitzero"`
}

type commentPatchBody struct {
	meta       `json:",inline"`
	Body       optional[string] `json:"body,omitzero"`
	IfRevision optional[int64]  `json:"if_revision,omitzero"`
}

func (b commentPatchBody) patch() (store.CommentPatch, error) {
	body, err := present(b.Body, "body")
	if err != nil {
		return store.CommentPatch{}, err
	}
	p := store.CommentPatch{Body: body}
	if b.IfRevision.Set {
		if b.IfRevision.Null {
			return store.CommentPatch{}, errs.Field("if_revision", "if_revision must be a positive integer.")
		}
		if err := store.CheckRevision(b.IfRevision.Value); err != nil {
			return store.CommentPatch{}, err
		}
		p.IfRevision = &b.IfRevision.Value
	}
	return p, nil
}

type addLinkBody struct {
	meta `json:",inline"`
	URL  optional[string] `json:"url,omitzero"`
}

type removeLinkBody struct {
	meta `json:",inline"`
	Link optional[string] `json:"link,omitzero"`
}

type relationBody struct {
	meta    `json:",inline"`
	Kind    optional[string] `json:"kind,omitzero"`
	IssueID optional[int64]  `json:"issue_id,omitzero"`
}

// metaBody is the body of a write that takes nothing but where it came from
// and why.
type metaBody struct {
	meta `json:",inline"`
}
