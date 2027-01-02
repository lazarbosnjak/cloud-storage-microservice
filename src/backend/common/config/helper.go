package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type CommonConfigHelper struct {
	slog slog.Logger
}

func NewConfigHandler(slog slog.Logger) *CommonConfigHelper {
	return &CommonConfigHelper{
		slog: slog,
	}
}

// reads key
func (ch *CommonConfigHelper) ReadString(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		//return "", fmt.Errorf("env variable %s not found", key)
		os.Exit(1)
	}

	return value
}

// reads key and converts to duration
func (ch *CommonConfigHelper) ReadDuration(key string) time.Duration {
	value := ch.ReadString(key)

	duration, err := time.ParseDuration(value)
	if err != nil {
		slog.Error("parsing duration", "value", value, "error", err)
		return 0
	}

	return duration
}

// reads key and converts to integer
func (ch *CommonConfigHelper) ReadInteger(key string) int {
	value := ch.ReadString(key)

	number, err := strconv.Atoi(value)
	if err != nil {
		slog.Error("convert string to int", "value", value, "error", err)
		return 0
	}

	return number
}

// reads key and converts to int64
func (ch *CommonConfigHelper) ReadInt64(key string) int64 {
	value := ch.ReadString(key)

	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		slog.Error("parsing int64", "key", key, "error", err)
		return 0
	}

	return number
}

// reads key and converts to int64
func (ch *CommonConfigHelper) ReadUint32(key string) uint32 {
	value := ch.ReadInteger(key)

	return uint32(value)
}

// reads key and converts to bool
func (ch *CommonConfigHelper) ReadBool(key string) bool {
	value := ch.ReadString(key)

	value = strings.ToLower(value)

	return (value == "true" || value == "1")
}
