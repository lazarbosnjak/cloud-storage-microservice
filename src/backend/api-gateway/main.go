package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"api-gateway/internal/startup"
	"api-gateway/internal/startup/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		logger.Error("failed to load .env file", "error", err)
	}

	config := config.NewConfig(logger)
	app := startup.NewServer(config, logger)
	app.Start()
}
