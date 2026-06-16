package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"barbersaas/apps/api/internal/config"
	"barbersaas/apps/api/internal/migrations"
	"barbersaas/apps/api/internal/platform/database"
)

func main() {
	dir := flag.String("dir", env("MIGRATIONS_DIR", "db/migrations"), "migrations directory")
	flag.Parse()

	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	files, err := migrations.Load(*dir)
	if err != nil {
		logger.Error("load migrations failed", "error", err)
		os.Exit(1)
	}

	if err := migrations.Apply(ctx, db, files); err != nil {
		logger.Error("apply migrations failed", "error", err)
		os.Exit(1)
	}

	logger.Info("migrations applied", "count", len(files))
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
