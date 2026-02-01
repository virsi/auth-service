package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/virsi/auth-service/sso/internal/config"
)

const (
	envLocal = "local"
	envDev = "dev"
	envProd = "prod"
)

func main() {
	// Entry point for the authentication service
	cfg := config.MustLoadConfig()
	fmt.Println("Loaded config:", cfg)

	log := setupLogger(cfg.Env)
	log.Info("Starting application", slog.String("env", cfg.Env))

	// init app
	// run server
}

func setupLogger(env string) *slog.Logger {
	var logger *slog.Logger

	switch env {
	case envLocal:
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})) // or another format suitable for dev
	case envProd:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	default:
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
	return logger
}
