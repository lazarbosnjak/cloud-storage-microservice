package config

import "time"

type Config struct {
	GrpcPort                string
	GracefulShutdownTimeout time.Duration
	NatsAddr                string

	Cassandra *cassandra

	Tracing *tracing

	TLSConfigFiles TLSConfigFiles
}

func NewConfig() *Config {
	return &Config{
		GrpcPort:                getString("GRPC_PORT"),
		GracefulShutdownTimeout: getDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		NatsAddr:                getString("NATS_ADDR"),
		Cassandra:               newCassandraConfig(),
		Tracing:                 newTracingConfig(),

		TLSConfigFiles: loadTLSConfigFiles(),
	}
}
