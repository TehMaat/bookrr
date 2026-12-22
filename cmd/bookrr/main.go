package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tehmaat/bookrr/internal/api"
	"github.com/tehmaat/bookrr/internal/app"
	"github.com/tehmaat/bookrr/internal/config"
	"github.com/tehmaat/bookrr/internal/logs"
	"github.com/tehmaat/bookrr/internal/store"
	"github.com/tehmaat/bookrr/web"
)

var version = "dev"

func main() {
	// bookrr user …: the login saved in the database (issue #119).
	if len(os.Args) > 1 && os.Args[1] == "user" {
		os.Exit(runUser(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	healthcheck := flag.Bool("healthcheck", false, "checks that the server responds and exits")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "err", err)
		os.Exit(1)
	}
	if *healthcheck {
		os.Exit(runHealthcheck(cfg))
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		slog.Error("data folder", "dir", cfg.DataDir, "err", err)
		os.Exit(1)
	}
	// From here on the messages also go to the files of the day, in the
	// data folder; before, to stderr alone.
	logFiles, err := logs.New(cfg.LogDir())
	if err != nil {
		slog.Warn("file logs disabled", "dir", cfg.LogDir(), "err", err)
	} else {
		logFiles.Configure(cfg.LogRetentionDays, cfg.LogMaxSize, cfg.LogLevel)
		slog.SetDefault(slog.New(logs.Handler(logFiles, os.Stderr)))
		defer logFiles.Close()
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		slog.Error("database", "path", cfg.DBPath(), "err", err)
		os.Exit(1)
	}
	defer st.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The options set from the web UI, under the environment.
	stored, err := st.ConfigValues(ctx)
	if err != nil {
		slog.Error("saved configuration", "err", err)
		os.Exit(1)
	}
	if full, err := config.Resolve(stored); err != nil {
		slog.Warn("configuration saved from the interface is invalid: using only the environment variables", "err", err)
	} else {
		cfg = full
	}
	// Moved to Wayfinderr (issue #110): no longer read, never an error.
	for _, k := range config.RemovedInEnv() {
		slog.Warn("variable no longer used: the missing films and the plan moved to Wayfinderr, remove it", "var", k)
	}
	runner := app.New(ctx, st)
	runner.Logs = logFiles
	svc := runner.Apply(cfg)
	server := api.New(cfg, st, svc.Syncer, svc.Buckets, svc.Hashes, svc.History, web.FS(), version)
	server.SetServices(svc)
	server.Reconfigure = runner.Apply
	server.Logs = logFiles

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	slog.Info("bookrr started", "version", version, "listen", cfg.Listen, "data", cfg.DataDir,
		"sync", cfg.SyncInterval.String(), "s3Scan", cfg.S3ScanInterval.String(), "releaseTag", cfg.ReleaseTag, "unit3d", cfg.Unit3DURL, "unit3dReleases", cfg.Unit3DReleasesInterval.String(), "logs", cfg.LogDir(), "logRetentionDays", cfg.LogRetentionDays, "logLevel", cfg.LogLevel.String())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

// runHealthcheck lets the distroless-style image check itself without curl.
func runHealthcheck(cfg config.Config) int {
	addr := cfg.Listen
	if addr != "" && addr[0] == ':' {
		addr = "127.0.0.1" + addr
	}
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get(fmt.Sprintf("http://%s/api/health", addr))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
