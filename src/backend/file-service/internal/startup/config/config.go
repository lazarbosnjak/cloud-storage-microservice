package config

import (
	"log/slog"
	"os"
	"strconv"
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
	SiloAccessKey      string
	SiloSecretKey      string
	SiloBucket         string
	SiloPingTimeout    time.Duration
	MinioAccessKey     string
	MinioSecretKey     string
	SiloUploadURLTTL   time.Duration
	SiloMaxUploadSize  int64
	SiloDownloadURLTTL time.Duration
}

func NewConfig() (*Config, error) {
	port := read("GRPC_PORT")
	gracefulTimeout := readDuration("GRACEFUL_SHUTDOWN_TIMEOUT")

	mongoHost := read("MONGO_HOST")
	mongoPort := read("MONGO_PORT")
	mongoUsername := read("MONGO_INITDB_ROOT_USERNAME")
	mongoPassword := read("MONGO_INITDB_ROOT_PASSWORD")
	mongoDB := read("MONGO_DB")
	mongoPingTimeout := readDuration("MONGO_PING_TIMEOUT")
	mongoDisconnectTimeout := readDuration("MONGO_DISCONNECT_TIMEOUT")
	pingDelay := readDuration("PING_DELAY")

	userServiceAddress := read("USER_SERVICE_ADDRESS")
	userServiceTimeout := readDuration("USER_SERVICE_TIMEOUT")

	tracingServiceName := read("TRACING_SERVICE_NAME")
	tracingOTLPEndpoint := read("TRACING_OTLP_ENDPOINT")

	defaultGlobalRequestTimeout := readDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT")
	breakerFailureThreshold := readInteger("BREAKER_FAILURE_THRESHOLD")
	breakerCooldown := readDuration("BREAKER_COOLDOWN")
	breakerIntervalCounter := readDuration("BREAKER_INTERVAL_COUNTER")

	siloHost := read("SILO_HOST")
	siloPort := read("SILO_PORT")
	siloAccessKey := read("SILO_ROOT_USER")
	siloSecretKey := read("SILO_ROOT_PASSWORD")
	siloBucket := read("SILO_BUCKET")
	siloPingTimeout := readDuration("SILO_PING_TIMEOUT")
	siloUploadURLTTL := readDuration("SILO_UPLOAD_URL_TTL")
	siloMaxUploadSize := readInt64("SILO_MAX_UPLOAD_SIZE")
	siloDownloadURLTTL := readDuration("SILO_DOWNLOAD_URL_TTL")

	return &Config{
		GRPCPort:                port,
		GracefulShutdownTimeout: gracefulTimeout,

		MongoHost:              mongoHost,
		MongoPort:              mongoPort,
		MongoUsername:          mongoUsername,
		MongoPassword:          mongoPassword,
		MongoDB:                mongoDB,
		MongoPingTimeout:       mongoPingTimeout,
		MongoDisconnectTimeout: mongoDisconnectTimeout,

		UserServiceAddress: userServiceAddress,
		UserServiceTimeout: userServiceTimeout,
		PingDelay:          pingDelay,

		TracingOTLPEndpoint: tracingOTLPEndpoint,
		TracingServiceName:  tracingServiceName,

		TLSConfigFiles: loadTLSConfigFiles(),

		DefaultGlobalRequestTimeout: defaultGlobalRequestTimeout,
		BreakerFailureThreshold:     uint(breakerFailureThreshold),
		BreakerCooldown:             breakerCooldown,
		BreakerIntervalCounter:      breakerIntervalCounter,

		SiloEndpoint:       siloHost + ":" + siloPort,
		SiloAccessKey:      siloAccessKey,
		SiloSecretKey:      siloSecretKey,
		SiloBucket:         siloBucket,
		SiloPingTimeout:    siloPingTimeout,
		SiloUploadURLTTL:   siloUploadURLTTL,
		SiloMaxUploadSize:  siloMaxUploadSize,
		SiloDownloadURLTTL: siloDownloadURLTTL,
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
