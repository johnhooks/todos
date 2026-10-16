package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/store"
)

// usageError is a mistake in how todos was called; it exits 2.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

func usagef(format string, args ...any) error {
	return usageError{fmt.Errorf(format, args...)}
}

// errReported means the errors were already printed, as by a command over
// several ids that reports each failure as it goes.
var errReported = errors.New("errors reported")

func unknownCommand(cmd *cobra.Command, name string) error {
	if s := cmd.SuggestionsFor(name); len(s) > 0 {
		return usagef("unknown command %q; did you mean %q?", name, s[0])
	}
	return usagef("unknown command %q", name)
}

// report prints err once and returns the exit code: 0 for none, 2 for a
// usage error, 1 for anything the store rejected or failed.
func (a *app) report(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errReported):
		return 1
	}
	var u usageError
	if errors.As(err, &u) {
		a.printError("usage", u.Error()+"; see todos --help", "")
		return 2
	}
	a.printStoreError(err)
	return 1
}

// printStoreError prints only what errs.Public allows. The detail of an
// internal error is already in the log, so the user is pointed there.
func (a *app) printStoreError(err error) {
	code, msg := errs.Public(err)
	field := ""
	if code != errs.CodeInternal {
		field = errs.FieldOf(err)
	} else {
		msg += " Details are in " + a.logPath() + "."
	}
	a.printError(code, msg, field)
}

func (a *app) printError(code, msg, field string) {
	if !a.json {
		fmt.Fprintln(a.stderr, "todos: "+clean(msg))
		return
	}
	type body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Field   string `json:"field,omitempty"`
	}
	out, _ := json.Marshal(struct {
		Error body `json:"error"`
	}{body{code, msg, field}})
	fmt.Fprintln(a.stderr, string(out))
}

func (a *app) logPath() string {
	path := a.dbPath
	if path == "" {
		var err error
		if path, err = store.Path(); err != nil {
			return "todos.log beside the database"
		}
	}
	return filepath.Join(filepath.Dir(path), "todos.log")
}

// args wraps a cobra argument check so a failure is a usage error.
func args(check cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, a []string) error {
		if err := check(cmd, a); err != nil {
			return usageError{err}
		}
		return nil
	}
}
