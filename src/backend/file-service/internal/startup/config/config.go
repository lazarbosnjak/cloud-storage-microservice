package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	GRPCPort                string
	GracefulShutdownTimeout time.Duration

	MongoHost              string
	MongoPort              string
	MongoUsername          string
	MongoPassword          string
	MongoDB                string
	MongoPingTimeout       time.Duration
	MongoDisconnectTimeout time.Duration

	UserServiceAddress string
	UserServiceTimeout time.Duration

	PingDelay time.Duration

	TracingOTLPEndpoint string
	TracingServiceName  string

	TLSConfigFiles TLSConfigFiles

	DefaultGlobalRequestTimeout time.Duration
	BreakerFailureThreshold     uint
	BreakerCooldown             time.Duration
	BreakerIntervalCounter      time.Duration

	SiloEndpoint       string
	SiloPublicEndpoint string
	SiloRegion         string
	SiloGrantSecret    string
	SiloGrantTTL       time.Duration
	SiloAccessKey      string
	SiloSecretKey      string
	SiloBucket         string
	SiloPingTimeout    time.Duration
	MinioAccessKey     string
	MinioSecretKey     string
	SiloUploadURLTTL   time.Duration
	SiloMaxUploadSize  int64
	SiloDownloadURLTTL time.Duration

	SweeperEnabled  bool
	SweeperInterval time.Duration
}

func NewConfig() (*Config, error) {

	return &Config{
		GRPCPort:                read("GRPC_PORT"),
		GracefulShutdownTimeout: readDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),

		MongoHost:              read("MONGO_HOST"),
		MongoPort:              read("MONGO_PORT"),
		MongoUsername:          read("MONGO_INITDB_ROOT_USERNAME"),
		MongoPassword:          read("MONGO_INITDB_ROOT_PASSWORD"),
		MongoDB:                read("MONGO_DB"),
		MongoPingTimeout:       readDuration("MONGO_PING_TIMEOUT"),
		MongoDisconnectTimeout: readDuration("MONGO_DISCONNECT_TIMEOUT"),

		UserServiceAddress: read("USER_SERVICE_ADDRESS"),
		UserServiceTimeout: readDuration("USER_SERVICE_TIMEOUT"),
		PingDelay:          readDuration("PING_DELAY"),

		TracingOTLPEndpoint: read("TRACING_OTLP_ENDPOINT"),
		TracingServiceName:  read("TRACING_SERVICE_NAME"),

		TLSConfigFiles: loadTLSConfigFiles(),

		DefaultGlobalRequestTimeout: readDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT"),
		BreakerFailureThreshold:     uint(readInteger("BREAKER_FAILURE_THRESHOLD")),
		BreakerCooldown:             readDuration("BREAKER_COOLDOWN"),
		BreakerIntervalCounter:      readDuration("BREAKER_INTERVAL_COUNTER"),

		SiloEndpoint:       read("SILO_HOST") + ":" + read("SILO_PORT"),
		SiloPublicEndpoint: read("SILO_PUBLIC_ENDPOINT"),
		SiloRegion:         read("SILO_REGION"),
		SiloGrantSecret:    read("SILO_GRANT_SECRET"),
		SiloGrantTTL:       readDuration("SILO_GRANT_TTL"),
		SiloAccessKey:      read("SILO_ACCESS_KEY"),
		SiloSecretKey:      read("SILO_SECRET_KEY"),
		SiloBucket:         read("SILO_BUCKET"),
		SiloPingTimeout:    readDuration("SILO_PING_TIMEOUT"),
		SiloUploadURLTTL:   readDuration("SILO_UPLOAD_URL_TTL"),
		SiloMaxUploadSize:  readInt64("SILO_MAX_UPLOAD_SIZE"),
		SiloDownloadURLTTL: readDuration("SILO_DOWNLOAD_URL_TTL"),

		SweeperEnabled:  readBool("SWEEPER_ENABLED"),
		SweeperInterval: readDuration("SWEEPER_INTERVAL"),
	}, nil
}

// reads key
func read(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		slog.Error("env variable %s not found", "key", key)
		os.Exit(1)
		return ""
	}

	return value
}

// reads key and converts to duration
func readDuration(key string) time.Duration {
	value := read(key)

	duration, err := time.ParseDuration(value)
	if err != nil {
		slog.Error("parsing duration", "error", err)
		return 0
	}

	return duration
}

// reads key and converts to integer
func readInteger(key string) int {
	value := read(key)

	number, err := strconv.Atoi(value)
	if err != nil {
		slog.Error("convert string to int", "error", err)
		return 0
	}

	return number
}

// reads key and converts to int64
func readInt64(key string) int64 {
	value := read(key)

	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		slog.Error("parsing int64", "key", key, "error", err)
		return 0
	}

	return number
}

// reads key and converts to bool
func readBool(key string) bool {
	value := strings.ToLower(read(key))

	return value == "true" || value == "1"
}
