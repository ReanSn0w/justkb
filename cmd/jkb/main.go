package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ReanSn0w/justkb/internal/archive"
	"github.com/ReanSn0w/justkb/internal/config"
	"github.com/ReanSn0w/justkb/internal/database"
	"github.com/ReanSn0w/justkb/internal/httpapi"
	"github.com/ReanSn0w/justkb/internal/maintenance"
)

func main() {
	if len(os.Args) == 1 {
		serve()
		return
	}
	var err error
	switch os.Args[1] {
	case "admin":
		err = runAdmin(os.Args[2:])
	case "migrate":
		err = runMigrate(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Println(`Usage:
  jkb                 Start the HTTP server
  jkb admin --help    Manage users
  jkb migrate --help  Manage database migrations`)
	default:
		err = fmt.Errorf("unknown command %q; run jkb --help", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(2)
	}
	if err := os.MkdirAll(cfg.StoragePath, 0o750); err != nil {
		logger.Error("create storage directory", "error", err)
		os.Exit(1)
	}
	connectContext, cancelConnect := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := database.Open(connectContext, cfg.DatabasePath)
	cancelConnect()
	if err != nil {
		logger.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	gate := &maintenance.Gate{}
	handler := httpapi.New(httpapi.Dependencies{
		Logger:            logger,
		Maintenance:       gate,
		StoragePath:       cfg.StoragePath,
		Database:          db,
		DB:                db,
		DatabasePath:      cfg.DatabasePath,
		SystemName:        cfg.SystemName,
		IconColor:         cfg.IconColor,
		CookieSecure:      cfg.CookieSecure,
		AttachmentMaxSize: cfg.AttachmentMaxSize,
	})
	server := &http.Server{
		Addr:              cfg.ListenAddress,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownContext, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	workerDone := make(chan struct{})
	go func() { defer close(workerDone); archive.NewService(db).Run(shutdownContext, gate, logger) }()
	defer func() { stop(); <-workerDone }()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("http server started", "address", cfg.ListenAddress)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			os.Exit(1)
		}
	case <-shutdownContext.Done():
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
			_ = server.Close()
			os.Exit(1)
		}
		logger.Info("http server stopped")
	}
}
