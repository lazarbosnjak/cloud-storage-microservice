package config

import (
	"log/slog"
	"time"

	configReader "common/config"
)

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
	conf := configReader.NewConfigHandler(*slog.Default())

	return &Config{
		GrpcPort:                conf.ReadString("GRPC_PORT"),
		GracefulShutdownTimeout: conf.ReadDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		CircutBreaker:           loadCircutBreaker(conf),
		Tracing:                 newTracingConfig(conf),
		TLSConfigFiles:          loadTLSConfigFiles(conf),
		Neo4J:                   loadNeo4JConfig(conf),

		UserServiceGRPCAddr: conf.ReadString("USER_SERVICE_GRPC_ADDR"),
	}
}
