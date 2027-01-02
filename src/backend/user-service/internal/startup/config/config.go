package config

import (
	"log/slog"
	"time"

	configReader "common/config"
)

type mongoConfig struct {
	Host               string
	Port               string
	Database           string
	InitDBRootUsername string
	InitDBRootPassword string
	PingTimeout        time.Duration
	DisconnectTimeout  time.Duration
}

type Config struct {
	GrpcPort                string
	GracefulShutdownTimeout time.Duration
	Mongo                   mongoConfig
	DefaultStorageQuota     int64

	logger *slog.Logger

	TracingOTLPEndpoint string
	TracingServiceName  string

	TLSConfigFiles TLSConfigFiles
}

func NewConfig(logger *slog.Logger) *Config {
	conf := configReader.NewConfigHandler(*logger)

	return &Config{
		GrpcPort:                conf.ReadString("GRPC_PORT"),
		GracefulShutdownTimeout: conf.ReadDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		Mongo: mongoConfig{
			Host:               conf.ReadString("MONGO_HOST"),
			Port:               conf.ReadString("MONGO_PORT"),
			Database:           conf.ReadString("MONGO_DB"),
			InitDBRootUsername: conf.ReadString("MONGO_INITDB_ROOT_USERNAME"),
			InitDBRootPassword: conf.ReadString("MONGO_INITDB_ROOT_PASSWORD"),
			PingTimeout:        conf.ReadDuration("MONGO_PING_TIMEOUT"),
			DisconnectTimeout:  conf.ReadDuration("MONGO_DISCONNECT_TIMEOUT"),
		},
		DefaultStorageQuota: conf.ReadInt64("DEFAULT_STORAGE_QUOTA_BYTES"),
		logger:              logger,

		TracingOTLPEndpoint: conf.ReadString("TRACING_OTLP_ENDPOINT"),
		TracingServiceName:  conf.ReadString("TRACING_SERVICE_NAME"),

		TLSConfigFiles: loadTLSConfigFiles(conf),
	}
}
