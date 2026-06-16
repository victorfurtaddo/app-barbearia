package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv      string
	HTTPAddr    string
	DatabaseURL string
	CORSOrigins []string
	LogLevel    slog.Level
}

func Load() Config {
	_ = godotenv.Load()

	level := slog.LevelInfo
	if strings.EqualFold(env("LOG_LEVEL", "info"), "debug") {
		level = slog.LevelDebug
	}

	return Config{
		AppEnv:      env("APP_ENV", "local"),
		HTTPAddr:    env("HTTP_ADDR", ":8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/barbersaas?sslmode=disable"),
		CORSOrigins: splitCSV(env("CORS_ORIGINS", "http://localhost:3000")),
		LogLevel:    level,
	}
}

func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			out = append(out, item)
		}
	}
	return out
}
