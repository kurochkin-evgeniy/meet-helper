package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"meet-helper/internal/adapters/external/llm"
	"meet-helper/internal/adapters/external/speechmock"
	httphandler "meet-helper/internal/adapters/http"
	"meet-helper/internal/adapters/pg"
	"meet-helper/internal/application"
	"meet-helper/internal/config"
	"meet-helper/internal/logger"
)

func main() {
	_ = logger.Init("info")
	cfg := config.MustLoad()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pool, err := pg.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("db connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pg.RunMigrations(cfg.DatabaseURL); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}

	speechClient := speechmock.New()
	llmClient := llm.New(cfg)
	app := application.New(cfg, pool, speechClient, llmClient)
	app.StartWorker()
	defer app.Shutdown()

	apiKeyRepo := pg.NewApiKeyRepo(pool)
	handler := httphandler.NewRouter(app, apiKeyRepo, cfg)

	srv := &http.Server{
		Addr:              cfg.ServerAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	go func() {
		slog.Info("server starting", "addr", cfg.ServerAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			cancel()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}
}
