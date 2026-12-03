// Command gobrew serves the gobrew HTTP API, a calculator for homebrewing
// recipes (bitterness, gravity, color, alcohol...).
//
// The server listens on the port given by the PORT environment variable
// (default 8080) and shuts down gracefully on SIGINT or SIGTERM.
package main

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

	"gobrew/pkg/handler"
)

const (
	defaultPort     = "8080"
	shutdownTimeout = 10 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Getenv("PORT")); err != nil {
		logger.Error("server stopped", slog.Any("error", err))
		os.Exit(1) //nolint:gocritic // exitAfterDefer: stop() only releases the signal handler
	}
}

// run serves the API on port until ctx is canceled, then shuts the server
// down gracefully.
func run(ctx context.Context, port string) error {
	if port == "" {
		port = defaultPort
	}

	srv := &http.Server{
		Addr:              net.JoinHostPort("", port),
		Handler:           handler.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)

	go func() {
		slog.InfoContext(ctx, "server listening", slog.String("addr", srv.Addr))
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("listening on %s: %w", srv.Addr, err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutting down: %w", err)
	}

	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listening on %s: %w", srv.Addr, err)
	}

	slog.InfoContext(ctx, "server stopped gracefully")

	return nil
}
