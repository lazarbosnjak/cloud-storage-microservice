package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"auth-service/internal/startup"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		logger.Error("failed to load .env file", "error", err)
	}

	startup.Start()

}
