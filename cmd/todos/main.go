package main

import (
	"context"
	"os"

	"todos/internal/cli"
	"todos/internal/logging"
	"todos/internal/store"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	// The logger comes first so all that follows can be traced. It touches
	// the disk only on its first entry, and without a database path it logs
	// to stderr.
	dbPath, pathErr := store.Path()
	logger, closer := logging.Open(dbPath)
	if pathErr != nil {
		logger.Error("no database path", "err", pathErr)
	}
	ctx := logging.ContextWithLogger(context.Background(), logger)

	code := cli.Execute(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, version)
	// Nothing is left to report a failed close of the log to.
	_ = closer.Close()
	os.Exit(code)
}
