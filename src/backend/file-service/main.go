package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"file-service/internal/startup"
	"file-service/internal/startup/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		logger.Error("failed to load .env file", "error", err)
	}

	cfg, err := config.NewConfig()
	if err != nil {
		logger.Error("invalid configuration", "err", err)
		os.Exit(1)
	}

	app := startup.NewServer(cfg)

	if err := app.Start(); err != nil {
		logger.Error("service exited with error", "err", err)
		os.Exit(1)
	}
}
