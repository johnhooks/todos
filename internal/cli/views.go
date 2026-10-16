package cli

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/query"
)

// viewFlags are the sort, page and --view flags every list command takes.
type viewFlags struct {
	sort          string
	desc          bool
	page, perPage int
	view          string
}

var pageFlags = []string{"sort", "desc", "page", "per-page"}

func (vf *viewFlags) register(cmd *cobra.Command, sorts, noun string) {
	fl := cmd.Flags()
	fl.StringVar(&vf.sort, "sort", "", "sort by "+sorts)
	fl.BoolVar(&vf.desc, "desc", false, "sort in descending order")
	fl.IntVar(&vf.page, "page", 0, "page number, from 1")
	fl.IntVar(&vf.perPage, "per-page", 0, noun+" per page; 0 lists every match")
	fl.StringVar(&vf.view, "view", "", "the whole view as JSON; - reads it from standard input")
}

// parse returns the view given with --view, and whether there was one. It
// holds the whole view, so the command's filter flags and the sort and page
// flags are refused beside it.
func (vf *viewFlags) parse(a *app, cmd *cobra.Command, filters []string) (query.View, bool, error) {
	if !cmd.Flags().Changed("view") {
		return query.View{}, false, nil
	}
	if anyChanged(cmd, slices.Concat(filters, pageFlags)...) {
		return query.View{}, true, usagef("--view holds the whole view; it cannot be combined with filter, sort or page flags")
	}
	v, err := a.parseView(vf.view)
	return v, true, err
}

// apply sets v's sort and page. --desc alone reverses the default sort field.
func (vf *viewFlags) apply(v *query.View, defaultSort string) {
	if vf.sort != "" || vf.desc {
		v.Sort = &query.Sort{Field: vf.sort, Direction: query.Asc}
		if vf.sort == "" {
			v.Sort.Field = defaultSort
		}
		if vf.desc {
			v.Sort.Direction = query.Desc
		}
	}
	v.Page, v.PerPage = vf.page, vf.perPage
}

// viewBuilder builds a view from flags. flags[i] is the flag that made filter
// i, so an error about that filter can name the flag.
type viewBuilder struct {
	view  query.View
	flags []string
}

func (b *viewBuilder) add(flag string, f query.Filter) {
	b.view.Filters = append(b.view.Filters, f)
	b.flags = append(b.flags, flag)
}

// listPage lists v and prints the page, naming the flag behind a rejected
// filter.
func listPage[T, O any](ctx context.Context, a *app, l lister[T, O], v query.View, flags []string) error {
	s, err := a.open(ctx)
	if err != nil {
		return err
	}
	page, err := l.list(s, ctx, v)
	if err != nil {
		return flagError(err, flags)
	}
	return printPage(a, l, page)
}

func flagError(err error, flags []string) error {
	var fe *query.FilterError
	if !errors.As(err, &fe) || fe.Index >= len(flags) {
		return err
	}
	return errs.Field(flags[fe.Index], "--"+flags[fe.Index]+": "+fe.Detail)
}

// parseView reads a view given inline or, for "-", from standard input.
// Unknown keys are refused, so a typo is not silently a wider list.
func (a *app) parseView(v string) (query.View, error) {
	raw, err := a.text(v)
	if err != nil {
		return query.View{}, err
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	var view query.View
	if err := dec.Decode(&view); err != nil {
		return query.View{}, usagef("--view is not a valid view: %v", err)
	}
	if dec.More() {
		return query.View{}, usagef("--view holds more than one JSON value")
	}
	return view, nil
}
