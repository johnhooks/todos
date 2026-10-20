package cli

import (
	"context"
	"errors"
	"fmt"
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
	fl.IntVar(&vf.perPage, "per-page", 0, fmt.Sprintf("%s per page, %d unless given; -1 lists every match", noun, query.DefaultPerPage))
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
func (vf *viewFlags) apply(cmd *cobra.Command, v *query.View, defaultSort string) error {
	if cmd.Flags().Changed("sort") && strings.TrimSpace(vf.sort) == "" {
		return usagef("--sort needs a field")
	}
	if vf.sort != "" || vf.desc {
		v.Sort = &query.Sort{Field: vf.sort, Direction: query.Asc}
		if vf.sort == "" {
			v.Sort.Field = defaultSort
		}
		if vf.desc {
			v.Sort.Direction = query.Desc
		}
	}
	// A View holds 0 for a page size left out, so a flag set to 0 is refused
	// here, as a JSON view's is.
	if cmd.Flags().Changed("per-page") && vf.perPage == 0 {
		return errs.Field("per-page", "--per-page must be 1 or more, or -1 for every match.")
	}
	v.Page, v.PerPage = vf.page, vf.perPage
	return nil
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

// listPage lists v and prints the page. b is the builder that made v from
// flags, nil for --view, so a rejected part of the view can name its flag.
func listPage[T, O any](ctx context.Context, a *app, l lister[T, O], v query.View, b *viewBuilder) error {
	s, err := a.open(ctx)
	if err != nil {
		return err
	}
	page, err := l.list(s, ctx, v)
	if err != nil {
		return flagError(err, b)
	}
	return printPage(a, l, page)
}

// flagError renames the store's view keys to the flags that set them; with
// --view the keys are what the user typed and stay.
func flagError(err error, b *viewBuilder) error {
	if b == nil {
		return err
	}
	_, msg := errs.Public(err)
	switch errs.FieldOf(err) {
	case "page":
		return errs.Field("page", "--"+msg)
	case "per_page":
		return errs.Field("per-page", "--per-page"+strings.TrimPrefix(msg, "per_page"))
	}
	var fe *query.FilterError
	if !errors.As(err, &fe) || fe.Index >= len(b.flags) {
		return err
	}
	return errs.Field(b.flags[fe.Index], "--"+b.flags[fe.Index]+": "+fe.Detail)
}

// parseView reads a view given inline or, for "-", from standard input. A
// view that is not one is a usage error, as a bad flag is.
func (a *app) parseView(v string) (query.View, error) {
	raw, err := a.text(v)
	if err != nil {
		return query.View{}, err
	}
	view, err := query.ParseView([]byte(raw))
	if err != nil {
		_, msg := errs.Public(err)
		// The usage error adds its own "; see todos --help".
		msg = strings.TrimSuffix(msg, ".")
		if rest, ok := strings.CutPrefix(msg, "The view "); ok {
			return query.View{}, usagef("--view %s", rest)
		}
		return query.View{}, usagef("--view: %s", strings.Replace(msg, " in the view", "", 1))
	}
	return view, nil
}
