package config

import (
	"log/slog"
	"time"

	configReader "common/config"
)

type Config struct {
	GrpcPort                string
	GracefulShutdownTimeout time.Duration

	Tracing *tracing

	TLSConfigFiles TLSConfigFiles
}

func NewConfig() *Config {
	conf := configReader.NewConfigHandler(*slog.Default())

	return &Config{
		GrpcPort:                conf.ReadString("GRPC_PORT"),
		GracefulShutdownTimeout: conf.ReadDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		Tracing:                 newTracingConfig(conf),

		TLSConfigFiles: loadTLSConfigFiles(conf),
	}
}
