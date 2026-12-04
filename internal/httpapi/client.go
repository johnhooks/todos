package httpapi

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/query"
	"todos/internal/store"
)

// ErrServer marks an internal error on the server. Its detail is in the
// server's log, never in the answer.
var ErrServer = errors.New("internal error on the server")

// Client is a store.Service that sends each operation to a server's HTTP
// API, so the command line works against a server as it does a local file.
type Client struct {
	base string
	http *http.Client
}

var _ store.Service = (*Client)(nil)

// NewClient checks addr before anything is sent: plain http only to this
// machine, since nothing else protects the list on the wire.
func NewClient(addr string) (*Client, error) {
	u, err := url.Parse(addr)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errs.Field("TODOS_SERVER", "TODOS_SERVER must be an http or https address, such as http://127.0.0.1:8090.")
	}
	if u.Scheme == "http" && !IsLoopback(u.Hostname()) {
		return nil, errs.Field("TODOS_SERVER", "TODOS_SERVER must be https unless the server is on this machine.")
	}
	// No route redirects, so a redirect is refused rather than followed: one
	// replays the method on another path, which turned a label delete into an
	// issue delete when a name cleaned away as a dot segment.
	noRedirects := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{
		base: strings.TrimRight(addr, "/"),
		http: &http.Client{Timeout: 30 * time.Second, CheckRedirect: noRedirects},
	}, nil
}

// IsLoopback reports whether host reaches only this machine.
func IsLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// metaOf is where a write came from and why, carried in ctx, for its body.
func metaOf(ctx context.Context) meta {
	var m meta
	if via := store.ViaOf(ctx); via != "" {
		m.Via = some(via)
	}
	if reason := store.ReasonOf(ctx); reason != "" {
		m.Reason = some(reason)
	}
	return m
}

// text is a patch field from a store patch of a string type.
func text[T ~string](p *T) optional[string] {
	if p == nil {
		return optional[string]{}
	}
	return some(string(*p))
}

// do sends one operation and reads its answer into out. A failure that is
// not the server's answer is logged here, as the store logs its own, so the
// command line's "details are in the log" holds. The log names the
// operation, never the URL, which can hold a name or a title.
func (c *Client) do(ctx context.Context, op, method, path string, params url.Values, body, out any) error {
	err := c.send(ctx, method, path, params, body, out)
	if err != nil && errs.CodeOf(err) == errs.Internal && !errors.Is(err, ErrServer) {
		logging.LoggerFromContext(ctx).LogAttrs(ctx, slog.LevelError, "server request failed",
			slog.String("op", op), slog.Any("err", err))
	}
	return err
}

func (c *Client) send(ctx context.Context, method, path string, params url.Values, body, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := jsonv2.Marshal(body)
		if err != nil {
			return unsendable(err)
		}
		reader = bytes.NewReader(data)
	}
	target := c.base + path
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return errs.Unexpected(fmt.Errorf("could not build the request, %w", err))
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		var withURL *url.Error
		if errors.As(err, &withURL) {
			err = withURL.Err
		}
		return errs.Unexpected(fmt.Errorf("could not reach the server, %w", err))
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return errs.Unexpected(fmt.Errorf("could not read the server's answer, %w", err))
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return errs.Unexpected(fmt.Errorf("the server answered %d, a redirect", resp.StatusCode))
	}
	if resp.StatusCode >= 400 {
		return failure(resp.StatusCode, data)
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := jsonv2.Unmarshal(data, out); err != nil {
		return errs.Unexpected(fmt.Errorf("could not read the server's answer, %w", err))
	}
	return nil
}

// unsendable explains a body that JSON cannot carry. Its fields are strings
// and numbers, so that is text that is not valid UTF-8, which the store would
// refuse too; it is refused here, naming the field, rather than mangled.
func unsendable(err error) error {
	var syn *jsontext.SyntacticError
	if errors.As(err, &syn) {
		if key, _ := keyOf(syn.JSONPointer); key != "" {
			return errs.Field(key, fmt.Sprintf("%s must be valid UTF-8.", key))
		}
	}
	return errs.Unexpected(fmt.Errorf("could not write the request, %w", err))
}

// failure turns an error answer back into the error the store gave, so the
// command line reports a server's refusal exactly as a local one.
func failure(status int, data []byte) error {
	var answer struct {
		Error errorBody `json:"error"`
	}
	if err := jsonv2.Unmarshal(data, &answer); err != nil || answer.Error.Code == "" {
		return errs.Unexpected(fmt.Errorf("the server answered %d without the error shape", status))
	}
	if answer.Error.Code == errs.Internal {
		return &errs.Error{Code: errs.Internal, Err: ErrServer}
	}
	e := &errs.Error{Code: answer.Error.Code, Msg: answer.Error.Message, Safe: true, Field: answer.Error.Field}
	// The cause the store gave locally, so the command line names the flag
	// that made the filter as it does on a local file.
	if f := answer.Error.Filter; f != nil {
		e.Err = &query.FilterError{Index: f.Index, Detail: f.Detail}
	}
	return e
}

func viewParams(v query.View) (url.Values, error) {
	if reflect.DeepEqual(v, query.View{}) {
		return nil, nil
	}
	data, err := jsonv2.Marshal(v)
	if err != nil {
		var syn *jsontext.SyntacticError
		if errors.As(err, &syn) {
			return nil, errs.Field("view", "The view must be valid UTF-8.")
		}
		return nil, errs.Unexpected(fmt.Errorf("could not write the view, %w", err))
	}
	return url.Values{"view": {string(data)}}, nil
}

func issuePath(id int64) string { return "/api/issues/" + strconv.FormatInt(id, 10) }

func projectPath(id int64) string { return "/api/projects/" + strconv.FormatInt(id, 10) }

func personPath(id int64) string { return "/api/people/" + strconv.FormatInt(id, 10) }

func commentPath(id int64) string { return "/api/comments/" + strconv.FormatInt(id, 10) }

// segment escapes a name for one path segment. PathEscape leaves . and ..
// alone, and the server's mux would clean them away as dot segments.
func segment(name string) string {
	if name == "." || name == ".." {
		return strings.ReplaceAll(name, ".", "%2E")
	}
	return url.PathEscape(name)
}

func (c *Client) AddIssue(ctx context.Context, in store.NewIssue) (store.Issue, error) {
	body := newIssueBody{
		meta: metaOf(ctx), Title: in.Title, Notes: in.Notes, Priority: string(in.Priority),
		WaitingOn: in.WaitingOn, OwedTo: in.OwedTo, DueOn: in.DueOn, SnoozedUntil: in.SnoozedUntil,
		Source: in.Source, ParentID: in.ParentID, Links: in.Links,
	}
	if in.Labels != nil {
		body.Labels = some(in.Labels)
	}
	if in.Status != "" {
		body.Status = some(string(in.Status))
	}
	if in.Today {
		body.Today = some(true)
	}
	// A nil project lets a sub-issue take its parent's; 0 names none.
	if in.ProjectID != nil {
		body.ProjectID = some(*in.ProjectID)
		body.ProjectID.Null = *in.ProjectID == 0
	}
	var d issueDetailJSON
	err := c.do(ctx, "add_issue", http.MethodPost, "/api/issues", nil, body, &d)
	return d.store().Issue, err
}

func (c *Client) GetIssue(ctx context.Context, id int64) (store.IssueDetail, error) {
	var d issueDetailJSON
	err := c.do(ctx, "get_issue", http.MethodGet, issuePath(id), nil, nil, &d)
	return d.store(), err
}

func (c *Client) ListIssues(ctx context.Context, v query.View) (query.Page[store.Issue], error) {
	params, err := viewParams(v)
	if err != nil {
		return query.Page[store.Issue]{}, err
	}
	var p pageJSON[issueJSON]
	err = c.do(ctx, "list_issues", http.MethodGet, "/api/issues", params, nil, &p)
	return fromPage(p, issueJSON.store), err
}

func (c *Client) UpdateIssue(ctx context.Context, id int64, p store.IssuePatch) (store.Issue, error) {
	body := issuePatchBody{
		meta: metaOf(ctx), Title: given(p.Title), Notes: given(p.Notes), Status: text(p.Status),
		Priority: text(p.Priority), WaitingOn: given(p.WaitingOn), OwedTo: given(p.OwedTo),
		DueOn: given(p.DueOn), SnoozedUntil: given(p.SnoozedUntil), Today: given(p.Today),
		ParentID: given(p.ParentID), ProjectID: given(p.ProjectID), Comment: given(p.Comment),
	}
	if p.AddLabels != nil {
		body.AddLabels = some(p.AddLabels)
	}
	if p.RemoveLabels != nil {
		body.RemoveLabels = some(p.RemoveLabels)
	}
	if p.IfRevision != nil {
		body.IfRevision = some(*p.IfRevision)
	}
	var d issueDetailJSON
	err := c.do(ctx, "update_issue", http.MethodPatch, issuePath(id), nil, body, &d)
	return d.store().Issue, err
}

func (c *Client) DeleteIssue(ctx context.Context, id int64) error {
	return c.do(ctx, "delete_issue", http.MethodDelete, issuePath(id), nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) RestoreIssue(ctx context.Context, id int64) error {
	return c.do(ctx, "restore_issue", http.MethodPost, issuePath(id)+"/restore", nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) PurgeIssue(ctx context.Context, id int64) error {
	return c.do(ctx, "purge_issue", http.MethodPost, issuePath(id)+"/purge", nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) AddComment(ctx context.Context, issueID int64, body string) (store.Comment, error) {
	var j commentJSON
	err := c.do(ctx, "add_comment", http.MethodPost, issuePath(issueID)+"/comments", nil,
		commentBody{meta: metaOf(ctx), Body: some(body)}, &j)
	return j.store(), err
}

func (c *Client) EditComment(ctx context.Context, id int64, p store.CommentPatch) (store.Comment, error) {
	body := commentPatchBody{meta: metaOf(ctx), Body: some(p.Body)}
	if p.IfRevision != nil {
		body.IfRevision = some(*p.IfRevision)
	}
	var j commentJSON
	err := c.do(ctx, "update_comment", http.MethodPatch, commentPath(id), nil, body, &j)
	return j.store(), err
}

func (c *Client) DeleteComment(ctx context.Context, id int64) (store.Comment, error) {
	var j commentJSON
	err := c.do(ctx, "delete_comment", http.MethodDelete, commentPath(id), nil, metaBody{metaOf(ctx)}, &j)
	return j.store(), err
}

func (c *Client) RestoreComment(ctx context.Context, id int64) (store.Comment, error) {
	var j commentJSON
	err := c.do(ctx, "restore_comment", http.MethodPost, commentPath(id)+"/restore", nil, metaBody{metaOf(ctx)}, &j)
	return j.store(), err
}

func (c *Client) PurgeComment(ctx context.Context, id int64) error {
	return c.do(ctx, "purge_comment", http.MethodPost, commentPath(id)+"/purge", nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) AddLabel(ctx context.Context, issueID int64, name string) error {
	return c.do(ctx, "add_label", http.MethodPut, issuePath(issueID)+"/labels/"+segment(name), nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) RemoveLabel(ctx context.Context, issueID int64, name string) error {
	return c.do(ctx, "remove_label", http.MethodDelete, issuePath(issueID)+"/labels/"+segment(name), nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) ListLabels(ctx context.Context) ([]store.LabelCount, error) {
	var labels []labelJSON
	err := c.do(ctx, "list_labels", http.MethodGet, "/api/labels", nil, nil, &labels)
	return nonEmpty(each(labels, labelJSON.store)), err
}

func (c *Client) AddLink(ctx context.Context, issueID int64, input string) (store.Link, error) {
	var j linkJSON
	err := c.do(ctx, "add_link", http.MethodPost, issuePath(issueID)+"/links", nil,
		addLinkBody{meta: metaOf(ctx), URL: some(input)}, &j)
	return j.store(), err
}

func (c *Client) RemoveLink(ctx context.Context, issueID int64, input string) (store.Link, error) {
	var j linkJSON
	err := c.do(ctx, "remove_link", http.MethodDelete, issuePath(issueID)+"/links", nil,
		removeLinkBody{meta: metaOf(ctx), Link: some(input)}, &j)
	return j.store(), err
}

func (c *Client) AddRelation(ctx context.Context, issueID int64, kind store.RelationKind, otherID int64) error {
	body := relationBody{meta: metaOf(ctx), Kind: some(string(kind)), IssueID: some(otherID)}
	return c.do(ctx, "add_relation", http.MethodPost, issuePath(issueID)+"/relations", nil, body, nil)
}

func (c *Client) RemoveRelation(ctx context.Context, a, b int64) error {
	return c.do(ctx, "remove_relation", http.MethodDelete, issuePath(a)+"/relations/"+strconv.FormatInt(b, 10), nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) CreateProject(ctx context.Context, in store.NewProject) (store.Project, error) {
	body := newProjectBody{meta: metaOf(ctx), Name: in.Name, Description: in.Description, TargetOn: in.TargetOn}
	if in.Status != "" {
		body.Status = some(string(in.Status))
	}
	var j projectJSON
	err := c.do(ctx, "create_project", http.MethodPost, "/api/projects", nil, body, &j)
	return j.store(), err
}

func (c *Client) GetProject(ctx context.Context, id int64) (store.Project, error) {
	var j projectJSON
	err := c.do(ctx, "get_project", http.MethodGet, projectPath(id), nil, nil, &j)
	return j.store(), err
}

func (c *Client) ProjectByName(ctx context.Context, name string) (store.Project, error) {
	var j projectJSON
	err := c.do(ctx, "project_by_name", http.MethodGet, "/api/projects/named/"+segment(name), nil, nil, &j)
	return j.store(), err
}

func (c *Client) ListProjects(ctx context.Context, v query.View) (query.Page[store.Project], error) {
	params, err := viewParams(v)
	if err != nil {
		return query.Page[store.Project]{}, err
	}
	var p pageJSON[projectJSON]
	err = c.do(ctx, "list_projects", http.MethodGet, "/api/projects", params, nil, &p)
	return fromPage(p, projectJSON.store), err
}

func (c *Client) UpdateProject(ctx context.Context, id int64, p store.ProjectPatch) (store.Project, error) {
	body := projectPatchBody{
		meta: metaOf(ctx), Name: given(p.Name), Description: given(p.Description),
		Status: text(p.Status), TargetOn: given(p.TargetOn),
	}
	var j projectJSON
	err := c.do(ctx, "update_project", http.MethodPatch, projectPath(id), nil, body, &j)
	return j.store(), err
}

func (c *Client) DeleteProject(ctx context.Context, id int64) error {
	return c.do(ctx, "delete_project", http.MethodDelete, projectPath(id), nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) RestoreProject(ctx context.Context, id int64) error {
	return c.do(ctx, "restore_project", http.MethodPost, projectPath(id)+"/restore", nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) PurgeProject(ctx context.Context, id int64) error {
	return c.do(ctx, "purge_project", http.MethodPost, projectPath(id)+"/purge", nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) CreatePerson(ctx context.Context, in store.NewPerson) (store.Person, error) {
	body := newPersonBody{meta: metaOf(ctx), Name: in.Name, Email: in.Emails, GitHub: in.GitHubLogins, LinearID: in.LinearIDs,
		SlackID: in.SlackIDs, Notes: in.Notes, PrivateNotes: in.PrivateNotes}
	var j personJSON
	err := c.do(ctx, "create_person", http.MethodPost, "/api/people", nil, body, &j)
	return j.store(), err
}

func (c *Client) GetPerson(ctx context.Context, id int64) (store.Person, error) {
	var j personJSON
	err := c.do(ctx, "get_person", http.MethodGet, personPath(id), nil, nil, &j)
	return j.store(), err
}

func (c *Client) PersonByName(ctx context.Context, name string) (store.Person, error) {
	var j personJSON
	err := c.do(ctx, "person_by_name", http.MethodGet, "/api/people/named/"+segment(name), nil, nil, &j)
	return j.store(), err
}

func (c *Client) ListPeople(ctx context.Context, v query.View) (query.Page[store.Person], error) {
	params, err := viewParams(v)
	if err != nil {
		return query.Page[store.Person]{}, err
	}
	var p pageJSON[personJSON]
	err = c.do(ctx, "list_people", http.MethodGet, "/api/people", params, nil, &p)
	return fromPage(p, personJSON.store), err
}

func (c *Client) UpdatePerson(ctx context.Context, id int64, p store.PersonPatch) (store.Person, error) {
	body := personPatchBody{
		meta: metaOf(ctx), Name: given(p.Name), Email: given(p.Emails), GitHub: given(p.GitHubLogins),
		LinearID: given(p.LinearIDs), SlackID: given(p.SlackIDs), Notes: given(p.Notes), PrivateNotes: given(p.PrivateNotes),
	}
	if p.IfRevision != nil {
		body.IfRevision = some(*p.IfRevision)
	}
	var j personJSON
	err := c.do(ctx, "update_person", http.MethodPatch, personPath(id), nil, body, &j)
	return j.store(), err
}

func (c *Client) DeletePerson(ctx context.Context, id int64) error {
	return c.do(ctx, "delete_person", http.MethodDelete, personPath(id), nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) RestorePerson(ctx context.Context, id int64) error {
	return c.do(ctx, "restore_person", http.MethodPost, personPath(id)+"/restore", nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) PurgePerson(ctx context.Context, id int64) error {
	return c.do(ctx, "purge_person", http.MethodPost, personPath(id)+"/purge", nil, metaBody{metaOf(ctx)}, nil)
}

func (c *Client) History(ctx context.Context, v query.View) (query.Page[store.Changeset], error) {
	params, err := viewParams(v)
	if err != nil {
		return query.Page[store.Changeset]{}, err
	}
	var p pageJSON[changesetJSON]
	err = c.do(ctx, "history", http.MethodGet, "/api/history", params, nil, &p)
	return fromPage(p, changesetJSON.store), err
}
