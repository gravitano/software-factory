// Command api is the Atlas API server and its maintenance commands.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/gits/atlas/api/internal/app"
	"github.com/gits/atlas/api/internal/auth"
	"github.com/gits/atlas/api/internal/config"
	"github.com/gits/atlas/api/internal/db"
	"github.com/gits/atlas/api/internal/seed"
)

const usage = `Atlas API server

Usage: api [command]

Commands:
  serve        Run the HTTP server (default)
  migrate      Apply pending database migrations
  seed         Create the admin user
  openapi      Print the OpenAPI document as JSON
  healthcheck  Probe GET /health on the local server (for container health checks)
`

func main() {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	_ = godotenv.Load()

	if err := run(command); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run(command string) error {
	switch command {
	case "openapi":
		spec, err := app.OpenAPI()
		if err != nil {
			return err
		}
		fmt.Println(string(spec))
		return nil
	case "healthcheck":
		port, err := config.Port()
		if err != nil {
			return err
		}
		return healthcheck(port)
	case "serve", "migrate", "seed":
	case "-h", "--help", "help":
		fmt.Print(usage)
		return nil
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", command)
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: config.LogLevel()})))
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := db.Connect(ctx, cfg.DatabaseURL, cfg.DBMaxConnections)
	if err != nil {
		return err
	}
	defer database.Close()

	switch command {
	case "migrate":
		return database.Migrate(ctx)
	case "seed":
		if err := database.Migrate(ctx); err != nil {
			return err
		}
		return seed.Run(ctx, database, auth.NewPasswords(),
			envOr("SEED_ADMIN_EMAIL", "admin@example.com"), envOr("SEED_ADMIN_PASSWORD", "password123"))
	default:
		return serve(ctx, cfg, database)
	}
}

func serve(ctx context.Context, cfg config.Config, database *db.DB) error {
	if cfg.RunMigrations {
		if err := database.Migrate(ctx); err != nil {
			return err
		}
	}
	go auth.CleanupExpired(ctx, database, time.Hour, func(deleted int64, err error) {
		switch {
		case err != nil:
			slog.Warn("failed to delete expired sessions", "error", err)
		case deleted > 0:
			slog.Info("deleted expired sessions", "deleted", deleted)
		}
	})

	server := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Handler:           app.New(database, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errs := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", server.Addr)
		errs <- server.ListenAndServe()
	}()

	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := server.Shutdown(shutdownCtx)
	slog.Info("shut down")
	return err
}

// healthcheck is a minimal HTTP/1.1 probe: nil when GET /health answers 200
// within 2 s.
func healthcheck(port int) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write([]byte("GET /health HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n")); err != nil {
		return err
	}
	status, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return err
	}
	if len(status) < 12 || status[9:12] != "200" {
		return errors.New("unhealthy: " + status)
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
