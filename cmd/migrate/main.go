package main

import (
	"log/slog"
	"os"

	"meet-helper/internal/adapters/pg"
	"meet-helper/internal/config"
)

func main() {
	cfg := config.MustLoad()
	if err := pg.RunMigrations(cfg.DatabaseURL); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations completed")
}
