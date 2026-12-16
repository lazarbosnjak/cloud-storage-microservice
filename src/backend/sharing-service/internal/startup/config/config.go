package config

import "time"

type Config struct {
	GrpcPort                string
	GracefulShutdownTimeout time.Duration
	Tracing                 *tracing
	TLSConfigFiles          TLSConfigFiles
	Neo4J                   neo4J
	CircutBreaker           circutBreaker

	UserServiceGRPCAddr string
}

func NewConfig() *Config {
	return &Config{
		GrpcPort:                getString("GRPC_PORT"),
		GracefulShutdownTimeout: getDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		CircutBreaker:           loadCircutBreaker(),
		Tracing:                 newTracingConfig(),
		TLSConfigFiles:          loadTLSConfigFiles(),
		Neo4J:                   loadNeo4JConfig(),

		UserServiceGRPCAddr: getString("USER_SERVICE_GRPC_ADDR"),
	}
}
