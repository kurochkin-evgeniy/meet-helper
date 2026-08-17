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
	"meet-helper/internal/adapters/external/speech"
	httphandler "meet-helper/internal/adapters/http"
	"meet-helper/internal/adapters/pg"
	"meet-helper/internal/application"
	"meet-helper/internal/config"
	"meet-helper/internal/logger"

	"golang.org/x/sync/errgroup"
)

func main() {
	_ = logger.Init("info")
	cfg := config.MustLoad()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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

	speechClient := speech.New(cfg)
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

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		slog.Info("server starting", "addr", cfg.ServerAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	})
	g.Go(func() error {
		<-ctx.Done()
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})

	if err := g.Wait(); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
