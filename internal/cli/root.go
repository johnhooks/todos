// Package cli is the todos command line: it parses arguments, calls the
// store and prints the result. Every rule about issues lives in the store.
package cli

import (
	"context"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"todos/internal/logging"
	"todos/internal/store"
)

// app holds what every command shares. It is built per run, so tests get a
// fresh one each time.
type app struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	now    func() time.Time

	json   bool
	reason string

	dbPath string
	// store and close are set together by open, on first use.
	store    store.Service
	close    func() error
	failures []failure
}

// Execute runs the command line with args and returns the exit code.
func Execute(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	a := &app{stdin: stdin, stdout: stdout, stderr: stderr, now: time.Now}
	return a.run(ctx, args, version)
}

func (a *app) run(ctx context.Context, args []string, version string) int {
	start := time.Now()
	root := a.newRoot(version)
	// After newRoot, since defining the flag resets a.json to its default.
	a.json = wantsJSON(args)
	root.SetArgs(args)
	root.SetIn(a.stdin)
	root.SetOut(a.stdout)
	root.SetErr(a.stderr)

	var cmd *cobra.Command
	err := unknownHelp(root, args)
	helpErr := err != nil
	if !helpErr {
		cmd, err = root.ExecuteContextC(store.WithVia(ctx, "cli"))
	}
	if a.close != nil {
		// The command's result stands; a failed close is only worth a log line.
		if err := a.close(); err != nil {
			logging.LoggerFromContext(ctx).Warn("could not close the database", "err", err)
		}
	}
	code := a.report(err)

	// Help and the version only print, so they leave no trace on disk.
	if helpErr || showsHelp(root, cmd, args) {
		return code
	}
	// Arguments and flag values are left out; they carry titles and names.
	name := root.Name()
	if cmd != nil && cmd != root {
		name = strings.TrimPrefix(cmd.CommandPath(), root.Name()+" ")
	}
	logging.LoggerFromContext(ctx).LogAttrs(ctx, slog.LevelInfo, "command",
		slog.String("command", name), slog.Int("exit_code", code),
		slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000))
	return code
}

// wantsJSON reports --json among args before a lone "--". pflag stops at
// the first bad flag, so without this a flag error before --json would print
// as text. A value that is literally --json is a flag to pflag too, so the
// two agree.
func wantsJSON(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == "--json" {
			return true
		}
		if v, ok := strings.CutPrefix(arg, "--json="); ok {
			b, err := strconv.ParseBool(v)
			return err == nil && b
		}
	}
	return false
}

// unknownHelp makes `todos <unknown> --help` a usage error. cobra shows the
// help flag before RunE runs, so the unknown name would get the root's help
// and exit 0.
func unknownHelp(root *cobra.Command, args []string) error {
	asked := false
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--help" || arg == "-h" {
			asked = true
		}
	}
	if !asked {
		return nil
	}
	target, rest, err := root.Find(args)
	if name := firstArg(rest); err == nil && target.HasSubCommands() && name != "" {
		return unknownCommand(target, name)
	}
	return nil
}

// firstArg is the first argument that is not a flag. Find leaves flags in
// what it returns, and a flag's value may follow it, but help is only asked
// with flags that take none.
func firstArg(args []string) string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	return ""
}

func showsHelp(root, cmd *cobra.Command, args []string) bool {
	switch {
	case cmd == nil:
		return false
	case cmd.Name() == "help" && cmd.Parent() == root:
		return true
	case cmd == root && len(args) == 0:
		return true
	}
	for _, name := range []string{"help", "version"} {
		if f := cmd.Flags().Lookup(name); f != nil && f.Changed {
			return true
		}
	}
	return false
}

// helpCmd replaces cobra's, which prints the root's help for an unknown
// topic and exits 0.
func helpCmd(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:   "help [command]",
		Short: "Help about any command",
		RunE: func(cmd *cobra.Command, args []string) error {
			target, rest, err := root.Find(args)
			if name := firstArg(rest); err != nil || name != "" {
				if name == "" {
					name = strings.Join(args, " ")
				}
				return unknownCommand(target, name)
			}
			return target.Help()
		},
	}
}

func (a *app) newRoot(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "todos",
		Short:         "A personal list of follow-ups",
		Version:       version,
		SilenceErrors: true,
		SilenceUsage:  true,
		// Set so an unknown command reaches RunE as an argument and is
		// reported as a usage error instead of cobra's untyped one.
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return unknownCommand(cmd, args[0])
			}
			return cmd.Help()
		},
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if a.reason != "" {
				// Checked once here, so a bad reason over several ids is one
				// error rather than one per id.
				if err := store.CheckReason(a.reason); err != nil {
					return err
				}
				cmd.SetContext(store.WithReason(cmd.Context(), a.reason))
			}
			return nil
		},
	}
	root.SetVersionTemplate("{{.Version}}\n")
	root.SetHelpCommand(helpCmd(root))
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetFlagErrorFunc(flagValueError)
	root.PersistentFlags().BoolVar(&a.json, "json", false, "print JSON instead of text")
	root.PersistentFlags().StringVar(&a.reason, "reason", "", "a one-line reason recorded with the change")

	root.AddCommand(
		a.addCmd(), a.listCmd(), a.showCmd(), a.editCmd(),
		a.statusCmd("done", "Mark issues done", store.StatusDone),
		a.statusCmd("drop", "Drop issues that no longer matter", store.StatusDropped),
		a.statusCmd("reopen", "Reopen issues", store.StatusOpen),
		a.waitCmd(),
		a.commentCmd(),
		a.labelCmd("label", "Put labels on an issue", store.Service.AddLabel),
		a.labelCmd("unlabel", "Take labels off an issue", store.Service.RemoveLabel),
		a.labelsCmd(),
		a.relateCmd(),
		a.unrelateCmd(),
		a.linkCmd("link <id> <url>...", "Link an issue to URLs or paths", store.Service.AddLink),
		a.linkCmd("unlink <id> <url-or-ref>...", "Remove links from an issue by URL, path or ref", store.Service.RemoveLink),
		a.deleteCmd("rm", "Delete issues with their sub-issues", store.Service.DeleteIssue),
		a.deleteCmd("restore", "Restore deleted issues", store.Service.RestoreIssue),
		a.purgeCmd(),
		a.projectCmd(),
	)
	return root
}

// open returns the store, opening it on first use so help and --version never
// create a database.
func (a *app) open(ctx context.Context) (store.Service, error) {
	if a.store != nil {
		return a.store, nil
	}
	path, err := store.Path()
	if err != nil {
		return nil, err
	}
	a.dbPath = path
	s, err := store.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	a.store, a.close = s, s.Close
	return s, nil
}
