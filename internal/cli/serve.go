package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"todos/internal/errs"
	"todos/internal/httpapi"
	"todos/internal/logging"
	"todos/internal/mcpserver"
	"todos/internal/web"
)

// shutdownGrace is how long a stopping server lets requests in flight finish.
const shutdownGrace = 10 * time.Second

func (a *app) serveCmd() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the HTTP API, MCP and the web pages over the database, on this machine only",
		Args:  args(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !localAddr(addr) {
				return usagef("--addr must be a loopback address and port, such as 127.0.0.1:8090, until sign-in exists")
			}
			st, err := a.openStore(cmd.Context())
			if err != nil {
				return err
			}
			logger := logging.LoggerFromContext(cmd.Context())
			// unexpected logs err where it happens, as the store logs its own
			// failures, so the message's "details are in the log" holds.
			unexpected := func(err error) error {
				logger.LogAttrs(cmd.Context(), slog.LevelError, "serve failed", slog.Any("err", err))
				return errs.Unexpected(err)
			}
			ln, err := net.Listen("tcp", addr)
			if errors.Is(err, syscall.EADDRINUSE) {
				return errs.Wrap(err, errs.AddressInUse, fmt.Sprintf("Could not listen on %s; something else is using it.", addr))
			}
			if err != nil {
				return unexpected(fmt.Errorf("could not listen on %s, %w", addr, err))
			}
			api := httpapi.NewServer(st, st.SchemaVersion)
			api.Mount("/mcp", mcpserver.New(st, cmd.Root().Version))
			api.Mount("/", web.New(st, st, a.now))
			srv := &http.Server{
				Handler:           api,
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       30 * time.Second,
				WriteTimeout:      30 * time.Second,
				IdleTimeout:       time.Minute,
				ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
				// Requests get a context of their own holding only the
				// logger, so the command's entry point and --reason never
				// reach their writes.
				BaseContext: func(net.Listener) context.Context {
					return logging.ContextWithLogger(context.Background(), logger)
				},
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			served := make(chan error, 1)
			go func() { served <- srv.Serve(ln) }()
			fmt.Fprintf(a.stdout, "Serving the API on http://%s and MCP on http://%[1]s/mcp\n", ln.Addr())
			fmt.Fprintf(a.stdout, "Today is on http://%s/today\n", ln.Addr())

			select {
			case err := <-served:
				return unexpected(fmt.Errorf("the server stopped, %w", err))
			case <-ctx.Done():
			}
			shutdown, cancel := context.WithTimeout(context.Background(), shutdownGrace)
			defer cancel()
			if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
				return unexpected(fmt.Errorf("could not stop the server, %w", err))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8090", "address to listen on; loopback only until sign-in exists")
	return cmd
}

// localAddr reports whether addr is a port on a host that reaches only this
// machine. An empty host listens everywhere, so it is not.
func localAddr(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || !httpapi.IsLoopback(host) {
		return false
	}
	_, err = net.LookupPort("tcp", port)
	return err == nil
}
