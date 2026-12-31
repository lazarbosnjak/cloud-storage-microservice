package config

import (
	configReader "common/config"
	"log/slog"
	"time"
)

type Config struct {
	GrpcPort                string
	GracefulShutdownTimeout time.Duration

	Cassandra *cassandra

	Tracing *tracing

	TLSConfigFiles TLSConfigFiles
}

func NewConfig() *Config {
	conf := configReader.NewConfigHandler(*slog.Default(), ".env")
	return &Config{
		GrpcPort:                conf.ReadString("GRPC_PORT"),
		GracefulShutdownTimeout: conf.ReadDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		Cassandra:               newCassandraConfig(*conf),
		Tracing:                 newTracingConfig(*conf),

		TLSConfigFiles: loadTLSConfigFiles(*conf),
	}
}
