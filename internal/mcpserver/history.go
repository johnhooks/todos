package mcpserver

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"slices"
	"time"

	"todos/internal/errs"
	"todos/internal/query"
	"todos/internal/store"
)

// trailEntry is one write in an issue's trail, as get_todo's history gives it.
type trailEntry struct {
	At      time.Time         `json:"at"`
	Via     string            `json:"via"`
	Reason  string            `json:"reason"`
	Kind    string            `json:"kind"`
	Fields  map[string][2]any `json:"fields,omitzero"`
	Other   []string          `json:"other,omitzero"`
	Comment *trailComment     `json:"comment,omitzero"`
	Ref     string            `json:"ref,omitzero"`
	URL     string            `json:"url,omitzero"`
	Labels  *trailLabels      `json:"labels,omitzero"`
}

// trailLabels are the label names a write put on and took off.
type trailLabels struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

// kindLabels is the entry for a write whose only effect on the issue was
// labels; a write that also changed the issue keeps that kind and carries
// the labels beside it.
const kindLabels = "labels"

// trailComment's Body is the text as it now reads, or [old, new] for an edit.
type trailComment struct {
	ID   int64 `json:"id"`
	Body any   `json:"body"`
}

type trailPerson struct {
	ID   int64   `json:"id"`
	Name *string `json:"name"`
}

// trailFields are the fields an entry gives with their values; trailOther
// are named without them, as notes can be long. closed_at follows status, so
// it is left out.
var (
	trailFields = []string{"title", "status", "priority", "due_on", "snoozed_until", "waiting_on", "owed_to"}
	trailOther  = []string{"notes", "parent_id", "project_id", "today_since"}
	trailKinds  = []store.ChangeKind{store.IssueCreated, store.IssueDeleted, store.IssueRestored, store.IssueUpdated,
		store.CommentAdded, store.CommentUpdated, store.LinkAdded, store.LinkRemoved}
	trailNames = map[store.ChangeKind]string{
		store.IssueCreated: "created", store.IssueDeleted: "deleted", store.IssueRestored: "restored",
		store.IssueUpdated: "changed", store.CommentAdded: "comment", store.CommentUpdated: "comment_edited",
		store.LinkAdded: "link_added", store.LinkRemoved: "link_removed",
	}
)

// withHistory adds the issue's trail to body, the issue as get_todo encodes
// it, which is always one JSON object.
func (t tools) withHistory(ctx context.Context, d store.IssueDetail, body []byte) ([]byte, error) {
	entries, err := t.trail(ctx, d)
	if err != nil {
		return nil, err
	}
	trail, err := jsonv2.Marshal(entries, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return nil, errs.Unexpected(err)
	}
	out := append(body[:len(body)-1:len(body)-1], `,"history":`...)
	return append(append(out, trail...), '}'), nil
}

// trail maps each of the issue's changesets to one entry, oldest first. A
// changeset that only touched relations or a comment that is now deleted has
// none.
func (t tools) trail(ctx context.Context, d store.IssueDetail) ([]trailEntry, error) {
	page, err := t.svc.History(ctx, query.View{Filters: []query.Filter{query.Is("issue_id", d.ID)}, PerPage: query.EveryMatch})
	if err != nil {
		return nil, err
	}
	bodies := map[int64]string{}
	for _, c := range d.Comments {
		bodies[c.ID] = c.Body
	}
	names := map[int64]*string{}
	for _, p := range append(slices.Clone(d.WaitingOn), d.OwedTo...) {
		names[p.ID] = &p.Name
	}
	people := func(v any) ([]trailPerson, error) {
		out := []trailPerson{}
		ids, _ := v.([]any)
		for _, raw := range ids {
			id, _ := raw.(int64)
			name, ok := names[id]
			if !ok {
				p, err := t.svc.GetPerson(ctx, id)
				switch {
				case errors.Is(err, errs.PersonNotFound):
				case err != nil:
					return nil, err
				default:
					name = &p.Name
				}
				names[id] = name
			}
			out = append(out, trailPerson{ID: id, Name: name})
		}
		return out, nil
	}

	entries := []trailEntry{}
	for _, cs := range page.Items {
		byKind := map[store.ChangeKind]store.Change{}
		labels := trailLabels{Added: []string{}, Removed: []string{}}
		for _, c := range cs.Changes {
			if c.IssueID != d.ID {
				continue
			}
			// Several labels can change in one write, so they are gathered
			// apart from byKind, which keeps one change of each kind.
			switch label := c.Fields["label"]; c.Kind {
			case store.LabelAdded:
				labels.Added = append(labels.Added, asString(label.New))
				continue
			case store.LabelRemoved:
				labels.Removed = append(labels.Removed, asString(label.Old))
				continue
			}
			if (c.Kind == store.CommentAdded || c.Kind == store.CommentUpdated) && !hasKey(bodies, c.CommentID) {
				continue
			}
			byKind[c.Kind] = c
		}
		changedLabels := len(labels.Added)+len(labels.Removed) > 0
		i := slices.IndexFunc(trailKinds, func(k store.ChangeKind) bool { _, ok := byKind[k]; return ok })
		if i < 0 && !changedLabels {
			continue
		}
		e := trailEntry{At: cs.At.UTC(), Via: cs.Via, Reason: cs.Reason, Kind: kindLabels}
		if changedLabels {
			e.Labels = &labels
		}
		if i < 0 {
			entries = append(entries, e)
			continue
		}
		kind := trailKinds[i]
		e.Kind = trailNames[kind]
		c := byKind[kind]
		switch kind {
		case store.IssueCreated, store.IssueUpdated:
			e.Fields, e.Other = map[string][2]any{}, []string{}
			for _, f := range trailFields {
				diff, ok := c.Fields[f]
				if !ok {
					continue
				}
				pair := [2]any{diff.Old, diff.New}
				if f == "waiting_on" || f == "owed_to" {
					if pair[0], err = people(diff.Old); err != nil {
						return nil, err
					}
					if pair[1], err = people(diff.New); err != nil {
						return nil, err
					}
				}
				e.Fields[f] = pair
			}
			for _, f := range trailOther {
				if _, ok := c.Fields[f]; ok {
					e.Other = append(e.Other, f)
				}
			}
			if added, ok := byKind[store.CommentAdded]; ok {
				e.Comment = &trailComment{ID: added.CommentID, Body: bodies[added.CommentID]}
			}
		case store.CommentAdded:
			e.Comment = &trailComment{ID: c.CommentID, Body: bodies[c.CommentID]}
		case store.CommentUpdated:
			body := c.Fields["body"]
			e.Comment = &trailComment{ID: c.CommentID, Body: [2]any{body.Old, body.New}}
		case store.LinkAdded, store.LinkRemoved:
			ref, url := c.Fields["ref"], c.Fields["url"]
			if kind == store.LinkAdded {
				e.Ref, e.URL = asString(ref.New), asString(url.New)
			} else {
				e.Ref, e.URL = asString(ref.Old), asString(url.Old)
			}
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func hasKey[K comparable, V any](m map[K]V, k K) bool {
	_, ok := m[k]
	return ok
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}
