package config

import (
	configReader "common/config"
	"log/slog"
	"time"
)

type Config struct {
	GrpcServerPort              string
	RestServerPort              string
	GracefulShutdownTimeout     time.Duration
	UserServiceGRPCAddr         string
	AuthServiceGRPCAddr         string
	JwtPublicKeyPath            string
	FileServiceGRPCAddr         string
	NotificationServiceGRPCAddr string
	SharingServiceGRPCAddr      string

	SiloProxyPort        string
	SiloInternalEndpoint string

	RateLimitRPS        uint
	RateLimitBucketSize uint
	RateLimitIdleTTL    time.Duration

	TracingServiceName  string
	TracingOTLPEndpoint string

	TLSConfigFiles TLSConfigFiles

	DefaultGlobalRequestTimeout time.Duration
	BreakerFailureThreshold     uint
	BreakerCooldown             time.Duration
	BreakerIntervalCounter      time.Duration

	CookieSecure bool
}

func NewConfig(logger *slog.Logger) *Config {
	conf := configReader.NewConfigHandler(*logger)

	return &Config{
		GrpcServerPort:              conf.ReadString("GRPC_PORT"),
		RestServerPort:              conf.ReadString("REST_PORT"),
		GracefulShutdownTimeout:     conf.ReadDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		UserServiceGRPCAddr:         conf.ReadString("USER_SERVICE_GRPC_ADDR"),
		AuthServiceGRPCAddr:         conf.ReadString("AUTH_SERVICE_GRPC_ADDR"),
		JwtPublicKeyPath:            conf.ReadString("JWT_PUBLIC_KEY_PATH"),
		FileServiceGRPCAddr:         conf.ReadString("FILE_SERVICE_GRPC_ADDR"),
		NotificationServiceGRPCAddr: conf.ReadString("NOTIFICATION_SERVICE_GRPC_ADDR"),
		SharingServiceGRPCAddr:      conf.ReadString("SHARING_SERVICE_GRPC_ADDR"),

		SiloProxyPort:        conf.ReadString("SILO_PROXY_PORT"),
		SiloInternalEndpoint: conf.ReadString("SILO_INTERNAL_ENDPOINT"),

		RateLimitRPS:        uint(conf.ReadUint32("RATE_LIMIT_RPS")),
		RateLimitBucketSize: uint(conf.ReadUint32("RATE_LIMIT_BUCKET_SIZE")),
		RateLimitIdleTTL:    conf.ReadDuration("RATE_LIMIT_IDLE_TTL"),

		TracingServiceName:  conf.ReadString("TRACING_SERVICE_NAME"),
		TracingOTLPEndpoint: conf.ReadString("TRACING_OTLP_ENDPOINT"),

		TLSConfigFiles: loadTLSConfigFiles(conf),

		DefaultGlobalRequestTimeout: conf.ReadDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT"),
		BreakerFailureThreshold:     uint(conf.ReadUint32("BREAKER_FAILURE_THRESHOLD")),
		BreakerCooldown:             conf.ReadDuration("BREAKER_COOLDOWN"),
		BreakerIntervalCounter:      conf.ReadDuration("BREAKER_INTERVAL_COUNTER"),

		CookieSecure: conf.ReadBool("COOKIE_SECURE"),
	}
}
