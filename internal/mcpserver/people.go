package mcpserver

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

// personResult is a person as the HTTP API answers one, without the private
// notes, which no tool passes on. A test keeps the two forms alike.
type personResult struct {
	Revision  int64      `json:"revision"`
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Email     []string   `json:"email"`
	GitHub    []string   `json:"github"`
	LinearID  []string   `json:"linear_id"`
	SlackID   []string   `json:"slack_id"`
	Notes     string     `json:"notes"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type peoplePage struct {
	Items      []personResult `json:"items"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PerPage    int            `json:"per_page"`
	TotalPages int            `json:"total_pages"`
	View       query.View     `json:"view"`
}

func toResult(p store.Person) personResult {
	r := personResult{
		Revision: p.Revision, ID: p.ID, Name: p.Name, Email: p.Emails, GitHub: p.GitHubLogins, LinearID: p.LinearIDs, SlackID: p.SlackIDs,
		Notes: p.Notes, CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(),
	}
	if !p.DeletedAt.IsZero() {
		deleted := p.DeletedAt.UTC()
		r.DeletedAt = &deleted
	}
	return r
}

// encodeResult writes v as the HTTP API writes its answers.
func encodeResult(v any) ([]byte, error) {
	return encoded(jsonv2.Marshal(v, jsonv2.Deterministic(true), jsontext.AllowInvalidUTF8(true)))
}

var peopleFields = []viewField{
	{"email", []query.Operator{query.OpIs}, "an email address, matched ignoring case against each of theirs; null for people with none"},
	{"github", []query.Operator{query.OpIs}, "a GitHub login, with or without @, matched ignoring case; null for people with none"},
	{"linear_id", []query.Operator{query.OpIs}, "a Linear user id, a UUID; null for people with none"},
	{"slack_id", []query.Operator{query.OpIs}, "a Slack member id such as U0123ABCD; null for people with none"},
	{"created_at", dateOps, "a date or time; is and is_not take only null"},
	{"updated_at", dateOps, "a date or time; is and is_not take only null"},
	{"deleted", []query.Operator{query.OpIs}, "true lists deleted people only"},
}

var peopleSorts = []string{"name", "created_at", "updated_at", "id"}

var listPeopleTool = &mcp.Tool{
	Name: "list_people",
	Description: fmt.Sprintf(`List the people the owner works with: who issues wait on or are owed to, with their emails, GitHub logins, Linear ids, Slack ids and the notes the owner shares about them. With no view it returns everyone not deleted, by name, %[1]d to a page. Look someone up here before adding them. A view narrows, searches, sorts and pages the list:
- search: text found in names, emails and notes.
- filters: a list of {field, operator, value}, all applied together. A filter on deleted replaces that default.
- sort: {field, direction}, direction asc or desc, by name, created_at, updated_at or id.
- page, from 1, and per_page: %[1]d unless given, -1 for everyone. total and total_pages say how many there are.
Operators: is and is_not take one value, or null for an empty field; before, after, before_inc and after_inc take a date (YYYY-MM-DD) or an RFC 3339 time; on takes a date.
Fields:
`, query.DefaultPerPage) + fieldLines(peopleFields),
	InputSchema: viewSchema(peopleFields, peopleSorts, "Which people to list, in what order and which page; see the tool's description."),
	Annotations: readOnly,
}

func (t tools) listPeople(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		View jsontext.Value `json:"view"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	var v query.View
	if in.View != nil {
		if in.View.Kind() != '{' {
			return nil, errs.Field("view", "view must be a JSON object.")
		}
		var err error
		if v, err = query.ParseView(in.View); err != nil {
			return nil, err
		}
	}
	p, err := t.svc.ListPeople(ctx, v)
	if err != nil {
		return nil, err
	}
	out := peoplePage{Items: make([]personResult, len(p.Items)), Total: p.Total, Page: p.Page, PerPage: p.PerPage, TotalPages: p.TotalPages, View: p.View}
	for i, person := range p.Items {
		out.Items[i] = toResult(person)
	}
	return encodeResult(out)
}

// personProps are the arguments add_person and update_person share.
func personProps() map[string]any {
	return map[string]any{
		"name":      map[string]any{"type": "string", "description": "Their name, unique among people."},
		"email":     identitiesProp("Their email addresses."),
		"github":    identitiesProp("Their GitHub logins; a leading @ is dropped."),
		"linear_id": identitiesProp("Their Linear user ids, each a UUID."),
		"slack_id":  identitiesProp("Their Slack member ids, such as U0123ABCD."),
		"notes":     map[string]any{"type": "string", "description": "What the owner shares about them, in markdown."},
		"reason":    map[string]any{"type": "string", "description": "Why, in one line; kept in the person's history."},
	}
}

func identitiesProp(about string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": about}
}

var addPersonTool = &mcp.Tool{
	Name: "add_person",
	Description: "Add a person the owner works with, with any ids known. Look them up with list_people first, by " +
		"email or another id; a name, email or id another person holds is refused as person_exists. " +
		"Answers with the person as list_people shows them.",
	InputSchema: objectSchema(personProps(), "name"),
	Annotations: adds,
}

func (t tools) addPerson(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		Name     string   `json:"name"`
		Email    []string `json:"email"`
		GitHub   []string `json:"github"`
		LinearID []string `json:"linear_id"`
		SlackID  []string `json:"slack_id"`
		Notes    string   `json:"notes"`
		Reason   *string  `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	ctx = writing(ctx, in.Reason)
	added, err := t.svc.CreatePerson(ctx, store.NewPerson{
		Name: in.Name, Emails: in.Email, GitHubLogins: in.GitHub, LinearIDs: in.LinearID, SlackIDs: in.SlackID, Notes: in.Notes,
	})
	if err != nil {
		return nil, err
	}
	return encodeResult(toResult(added))
}

// personCleared are the fields update_person clears with null.
var personCleared = []string{"email", "github", "linear_id", "slack_id", "notes"}

var updatePersonTool = &mcp.Tool{
	Name: "update_person",
	Description: "Change a person: their name, ids or notes. Give only the fields to change; null clears " + either(personCleared) + ". " +
		"Each list of ids replaces that service's whole list: to add an id, give the list last read with the new id in it. " +
		"Changing notes or ids needs if_revision, the person's revision as last read from list_people or a write's answer; " +
		"if they have changed since, the update is refused as person_stale: reread and re-evaluate the edit before retrying. " +
		"Answers with the person as list_people shows them.",
	InputSchema: updatePersonSchema(),
	Annotations: destructive,
}

func updatePersonSchema() json.RawMessage {
	props := personProps()
	for _, key := range personCleared {
		p := props[key].(map[string]any)
		p["type"] = []any{p["type"], "null"}
	}
	props["id"] = map[string]any{"type": "integer", "minimum": 1, "description": "The person's id."}
	props["if_revision"] = map[string]any{"type": "integer", "minimum": 1, "maximum": store.MaxRevision,
		"description": "The person's revision as last read; needed to change notes or ids."}
	return objectSchema(props, "id")
}

func (t tools) updatePerson(ctx context.Context, args []byte) ([]byte, error) {
	var in struct {
		ID         *int64             `json:"id"`
		IfRevision *int64             `json:"if_revision"`
		Name       *string            `json:"name"`
		Email      optional[[]string] `json:"email"`
		GitHub     optional[[]string] `json:"github"`
		LinearID   optional[[]string] `json:"linear_id"`
		SlackID    optional[[]string] `json:"slack_id"`
		Notes      optional[string]   `json:"notes"`
		Reason     *string            `json:"reason"`
	}
	if err := read(args, &in); err != nil {
		return nil, err
	}
	id, err := recordID(in.ID)
	if err != nil {
		return nil, err
	}
	p := store.PersonPatch{
		Name: in.Name, Emails: in.Email.orClear([]string{}), GitHubLogins: in.GitHub.orClear([]string{}),
		LinearIDs: in.LinearID.orClear([]string{}), SlackIDs: in.SlackID.orClear([]string{}), Notes: in.Notes.orClear(""),
	}
	// Notes and lists of ids are written whole, so either would drop what
	// another session added since the agent read them; a name would not.
	if in.Notes.Set || in.Email.Set || in.GitHub.Set || in.LinearID.Set || in.SlackID.Set || in.IfRevision != nil {
		seen, err := readRevision(in.IfRevision, "person")
		if err != nil {
			return nil, err
		}
		p.IfRevision = &seen
	}
	ctx = writing(ctx, in.Reason)
	updated, err := t.svc.UpdatePerson(ctx, id, p)
	if err != nil {
		return nil, err
	}
	return encodeResult(toResult(updated))
}
