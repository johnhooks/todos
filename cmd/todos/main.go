package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"todos/internal/logging"
	"todos/internal/store"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	// The log opens before anything else so all that follows can be traced.
	// Without a database path it still gets a logger, on stderr.
	dbPath, pathErr := store.Path()
	logger, closer := logging.Open(dbPath)
	if pathErr != nil {
		logger.Error("no database path", "err", pathErr)
	}
	ctx := logging.ContextWithLogger(context.Background(), logger)

	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	closer.Close()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("todos", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}

	fmt.Fprintln(stderr, "todos: no commands yet; see docs/roadmap.md")
	return 2
}
