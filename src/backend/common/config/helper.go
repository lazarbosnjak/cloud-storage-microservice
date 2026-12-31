package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type CommonConfigHelper struct {
	slog    slog.Logger
	envPath string
	envMap  map[string]string
}

func NewConfigHandler(slog slog.Logger, envPath string) *CommonConfigHelper {
	ch := &CommonConfigHelper{
		slog:    slog,
		envPath: envPath,
		envMap:  make(map[string]string),
	}

	if err := ch.loadEnvFile(); err != nil {
		ch.slog.Error("failed to load env file", "path", envPath, "error", err)
	}

	return ch
}

// loadEnvFile reads and parses the .env file into ch.envMap
func (ch *CommonConfigHelper) loadEnvFile() error {
	data, err := os.ReadFile(ch.envPath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, `"'`)

		ch.envMap[key] = value
	}

	return nil
}

// reads key
func (ch *CommonConfigHelper) ReadString(key string) string {
	if value, ok := ch.envMap[key]; ok && value != "" {
		return value
	}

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
