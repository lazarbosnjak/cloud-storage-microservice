package config

import "time"

type Config struct {
	GrpcPort                string
	GracefulShutdownTimeout time.Duration

	Tracing *tracing

	TLSConfigFiles TLSConfigFiles
}

func NewConfig() *Config {
	return &Config{
		GrpcPort:                getString("GRPC_PORT"),
		GracefulShutdownTimeout: getDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		Tracing:                 newTracingConfig(),

		TLSConfigFiles: loadTLSConfigFiles(),
	}
}
