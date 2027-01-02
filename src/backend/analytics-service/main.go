package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"analytics-service/internal/startup"
	"analytics-service/internal/startup/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		logger.Error("failed to load .env file", "error", err)
	}

	cfg := config.NewConfig()
	server := startup.NewServer(cfg, logger)
	server.Start()
}
