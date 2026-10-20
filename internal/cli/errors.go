package cli

import (
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/store"
)

// usageError is a mistake in how todos was called; it exits 2.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

func usagef(format string, args ...any) error {
	return usageError{fmt.Errorf(format, args...)}
}

// errReported means the command recorded its failures with fail, as one
// over several ids does, and report prints them.
var errReported = errors.New("errors reported")

// failure is one failed target of a command over several ids, labels or
// links, the target as the user gave it.
type failure struct {
	target string
	err    error
}

func (a *app) fail(target string, err error) { a.failures = append(a.failures, failure{target, err}) }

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
		a.printFailures()
		return 1
	}
	var u usageError
	if errors.As(err, &u) {
		a.printError(errs.Usage, u.Error()+"; see todos --help", "")
		return 2
	}
	a.printStoreError(err)
	return 1
}

type errorBody struct {
	Code    errs.Code `json:"code"`
	Message string    `json:"message"`
	Field   string    `json:"field,omitempty"`
	Target  string    `json:"target,omitempty"`
}

// storeError holds only what errs.Public allows. The detail of an internal
// error is already in the log, so the user is pointed there.
func (a *app) storeError(err error) errorBody {
	code, msg := errs.Public(err)
	field := ""
	switch {
	case code != errs.Internal:
		field = errs.FieldOf(err)
	case errors.Is(err, httpapi.ErrServer):
		msg += " Details are in the server's log."
	default:
		msg += " Details are in " + a.logPath() + "."
	}
	return errorBody{Code: code, Message: msg, Field: field}
}

func (a *app) printStoreError(err error) {
	b := a.storeError(err)
	a.printError(b.Code, b.Message, b.Field)
}

func (a *app) printError(code errs.Code, msg, field string) {
	if !a.json {
		fmt.Fprintln(a.stderr, "todos: "+clean(msg))
		return
	}
	a.printErrorJSON(errorBody{Code: code, Message: msg, Field: field}, nil)
}

// printFailures prints a line per failure as text. As JSON it prints one
// object, so a caller parses one value whatever failed: error is the first
// failure, and errors lists them all when there is more than one.
func (a *app) printFailures() {
	if !a.json {
		for _, f := range a.failures {
			a.printStoreError(f.err)
		}
		return
	}
	if len(a.failures) == 0 {
		return
	}
	first := a.storeError(a.failures[0].err)
	var all []errorBody
	if len(a.failures) > 1 {
		for _, f := range a.failures {
			b := a.storeError(f.err)
			b.Target = f.target
			all = append(all, b)
		}
	}
	a.printErrorJSON(first, all)
}

func (a *app) printErrorJSON(first errorBody, all []errorBody) {
	out, _ := jsonv2.Marshal(struct {
		Error  errorBody   `json:"error"`
		Errors []errorBody `json:"errors,omitempty"`
	}{first, all}, asBefore)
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

// args wraps a cobra argument check so a failure is a usage error, worded
// from the command's usage line rather than cobra's message.
func args(check cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, a []string) error {
		if err := check(cmd, a); err != nil {
			name := strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" ")
			if !strings.Contains(cmd.Use, " ") {
				return usagef("%s takes no arguments", name)
			}
			return usagef("%s takes %s", name, strings.SplitN(cmd.Use, " ", 2)[1])
		}
		return nil
	}
}

// pflag words a bad value as `invalid argument "x" for "-p, --per-page" flag:
// strconv.ParseInt: ...`; only the flag and its type matter to the user.
var invalidFlag = regexp.MustCompile(`^invalid argument ".*" for "(?:-\w, )?--([\w-]+)" flag: `)

func flagValueError(cmd *cobra.Command, err error) error {
	m := invalidFlag.FindStringSubmatch(err.Error())
	if m == nil {
		return usageError{err}
	}
	f := cmd.Flags().Lookup(m[1])
	if f == nil {
		return usageError{err}
	}
	switch f.Value.Type() {
	case "int", "int64", "uint", "uint64":
		return usagef("--%s must be a whole number", m[1])
	case "bool":
		return usagef("--%s must be true or false", m[1])
	}
	return usagef("--%s has a value it cannot take", m[1])
}
