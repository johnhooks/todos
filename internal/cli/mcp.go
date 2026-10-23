package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/logging"
	"todos/internal/mcpserver"
)

func (a *app) mcpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve MCP over standard input and output, for a client that launches it",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			svc, err := a.open(cmd.Context())
			if err != nil {
				return err
			}
			logger := logging.LoggerFromContext(cmd.Context())
			// A context holding only the logger, as serve gives its requests,
			// so the command's entry point and --reason never reach its writes.
			ctx, stop := signal.NotifyContext(logging.ContextWithLogger(context.Background(), logger), os.Interrupt, syscall.SIGTERM)
			defer stop()
			// Every byte on standard output is read as protocol, so the
			// command prints nothing of its own.
			if err := mcpserver.Serve(ctx, svc, cmd.Root().Version, a.stdin, a.stdout); err != nil {
				logger.LogAttrs(ctx, slog.LevelError, "mcp failed", slog.Any("err", err))
				return errs.Unexpected(fmt.Errorf("the MCP session failed, %w", err))
			}
			return nil
		},
	}
}
