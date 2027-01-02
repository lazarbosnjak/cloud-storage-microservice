package config

import (
	"log/slog"
	"time"

	configReader "common/config"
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
	SiloDownloadURLTTL time.Duration

	SweeperEnabled      bool
	SweeperInterval     time.Duration
	SweeperOrphanMinAge time.Duration
}

func NewConfig() (*Config, error) {
	conf := configReader.NewConfigHandler(*slog.Default())

	return &Config{
		GRPCPort:                conf.ReadString("GRPC_PORT"),
		GracefulShutdownTimeout: conf.ReadDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),

		MongoHost:              conf.ReadString("MONGO_HOST"),
		MongoPort:              conf.ReadString("MONGO_PORT"),
		MongoUsername:          conf.ReadString("MONGO_INITDB_ROOT_USERNAME"),
		MongoPassword:          conf.ReadString("MONGO_INITDB_ROOT_PASSWORD"),
		MongoDB:                conf.ReadString("MONGO_DB"),
		MongoPingTimeout:       conf.ReadDuration("MONGO_PING_TIMEOUT"),
		MongoDisconnectTimeout: conf.ReadDuration("MONGO_DISCONNECT_TIMEOUT"),

		UserServiceAddress: conf.ReadString("USER_SERVICE_ADDRESS"),
		UserServiceTimeout: conf.ReadDuration("USER_SERVICE_TIMEOUT"),
		PingDelay:          conf.ReadDuration("PING_DELAY"),

		TracingOTLPEndpoint: conf.ReadString("TRACING_OTLP_ENDPOINT"),
		TracingServiceName:  conf.ReadString("TRACING_SERVICE_NAME"),

		TLSConfigFiles: loadTLSConfigFiles(conf),

		DefaultGlobalRequestTimeout: conf.ReadDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT"),
		BreakerFailureThreshold:     uint(conf.ReadInteger("BREAKER_FAILURE_THRESHOLD")),
		BreakerCooldown:             conf.ReadDuration("BREAKER_COOLDOWN"),
		BreakerIntervalCounter:      conf.ReadDuration("BREAKER_INTERVAL_COUNTER"),

		SiloEndpoint:       conf.ReadString("SILO_HOST") + ":" + conf.ReadString("SILO_PORT"),
		SiloPublicEndpoint: conf.ReadString("SILO_PUBLIC_ENDPOINT"),
		SiloRegion:         conf.ReadString("SILO_REGION"),
		SiloGrantSecret:    conf.ReadString("SILO_GRANT_SECRET"),
		SiloGrantTTL:       conf.ReadDuration("SILO_GRANT_TTL"),
		SiloAccessKey:      conf.ReadString("SILO_ACCESS_KEY"),
		SiloSecretKey:      conf.ReadString("SILO_SECRET_KEY"),
		SiloBucket:         conf.ReadString("SILO_BUCKET"),
		SiloPingTimeout:    conf.ReadDuration("SILO_PING_TIMEOUT"),
		SiloUploadURLTTL:   conf.ReadDuration("SILO_UPLOAD_URL_TTL"),
		SiloDownloadURLTTL: conf.ReadDuration("SILO_DOWNLOAD_URL_TTL"),

		SweeperEnabled:      conf.ReadBool("SWEEPER_ENABLED"),
		SweeperInterval:     conf.ReadDuration("SWEEPER_INTERVAL"),
		SweeperOrphanMinAge: conf.ReadDuration("SWEEPER_ORPHAN_MIN_AGE"),
	}, nil
}
