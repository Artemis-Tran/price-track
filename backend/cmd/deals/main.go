// Command deals runs the deal finder: the HTTP API, the background worker and
// database migrations, selected by subcommand.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"price-track-backend/internal/api"
	"price-track-backend/internal/db"
	"price-track-backend/internal/scheduler"
)

const usage = `usage: deals <command>

commands:
  serve        run migrations, then serve the HTTP API
  worker       check prices on a schedule (WORKER_INTERVAL, default 24h)
  migrate      apply database migrations and exit
  healthcheck  exit 0 if the local API answers /healthz (for container health checks)`

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// A local .env is convenient for `go run`; containers get real env vars.
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var err error
	switch os.Args[1] {
	case "serve":
		err = serve(ctx)
	case "worker":
		err = worker(ctx)
	case "migrate":
		err = migrate(ctx)
	case "healthcheck":
		err = healthcheck()
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		slog.Error("exiting", "command", os.Args[1], "error", err)
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func databaseURL() (string, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return "", errors.New("DATABASE_URL is not set")
	}
	return url, nil
}

func migrate(ctx context.Context) error {
	url, err := databaseURL()
	if err != nil {
		return err
	}
	conn, err := db.Open(ctx, url, time.Minute)
	if err != nil {
		return err
	}
	defer conn.Close()
	return db.Migrate(ctx, conn)
}

func serve(ctx context.Context) error {
	url, err := databaseURL()
	if err != nil {
		return err
	}
	conn, err := db.Open(ctx, url, time.Minute)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := db.Migrate(ctx, conn); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              env("LISTEN_ADDR", ":8081"),
		Handler:           api.New(conn).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func worker(ctx context.Context) error {
	url, err := databaseURL()
	if err != nil {
		return err
	}
	interval, err := time.ParseDuration(env("WORKER_INTERVAL", "24h"))
	if err != nil {
		return fmt.Errorf("WORKER_INTERVAL: %w", err)
	}
	browser, _ := strconv.ParseBool(env("SCRAPER_BROWSER", "false"))

	conn, err := db.Open(ctx, url, time.Minute)
	if err != nil {
		return err
	}
	defer conn.Close()

	sch := scheduler.New(conn, browser)
	defer sch.Stop()

	slog.Info("worker started", "interval", interval, "browser", browser)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		runCtx, cancel := context.WithTimeout(ctx, time.Hour)
		sch.CheckAllPrices(runCtx)
		cancel()

		select {
		case <-ctx.Done():
			slog.Info("worker stopping")
			return nil
		case <-ticker.C:
		}
	}
}

func healthcheck() error {
	addr := env("LISTEN_ADDR", ":8081")
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1" + port(addr) + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz returned %d", resp.StatusCode)
	}
	return nil
}

// port returns the ":port" suffix of a listen address such as ":8081" or "0.0.0.0:8081".
func port(addr string) string {
	if i := strings.LastIndexByte(addr, ':'); i >= 0 {
		return addr[i:]
	}
	return ":" + addr
}
