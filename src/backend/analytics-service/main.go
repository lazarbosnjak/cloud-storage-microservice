package main

import (
	"log/slog"
	"os"

	"analytics-service/internal/startup"
	"analytics-service/internal/startup/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	cfg := config.NewConfig()
	server := startup.NewServer(cfg, logger)
	server.Start()
}
