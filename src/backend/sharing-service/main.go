package main

import (
	"log/slog"
	"os"

	"sharing-service/internal/startup"
	"sharing-service/internal/startup/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	cfg := config.NewConfig()
	server := startup.NewServer(cfg, logger)
	server.Start()
}
