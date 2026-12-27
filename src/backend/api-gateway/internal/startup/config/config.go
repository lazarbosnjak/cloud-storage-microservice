package config

import (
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
}

func NewConfig(logger *slog.Logger) *Config {
	tlsConfigFiles := loadTLSConfigFiles()

	return &Config{
		GrpcServerPort:              getString("GRPC_PORT"),
		RestServerPort:              getString("REST_PORT"),
		GracefulShutdownTimeout:     getDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
		UserServiceGRPCAddr:         getString("USER_SERVICE_GRPC_ADDR"),
		AuthServiceGRPCAddr:         getString("AUTH_SERVICE_GRPC_ADDR"),
		JwtPublicKeyPath:            getString("JWT_PUBLIC_KEY_PATH"),
		FileServiceGRPCAddr:         getString("FILE_SERVICE_GRPC_ADDR"),
		NotificationServiceGRPCAddr: getString("NOTIFICATION_SERVICE_GRPC_ADDR"),

		SiloProxyPort:        getString("SILO_PROXY_PORT"),
		SiloInternalEndpoint: getString("SILO_INTERNAL_ENDPOINT"),

		RateLimitRPS:        getUInt("RATE_LIMIT_RPS"),
		RateLimitBucketSize: getUInt("RATE_LIMIT_BUCKET_SIZE"),
		RateLimitIdleTTL:    getDuration("RATE_LIMIT_IDLE_TTL"),

		TracingServiceName:  getString("TRACING_SERVICE_NAME"),
		TracingOTLPEndpoint: getString("TRACING_OTLP_ENDPOINT"),

		TLSConfigFiles: tlsConfigFiles,

		DefaultGlobalRequestTimeout: getDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT"),
		BreakerFailureThreshold:     getUInt("BREAKER_FAILURE_THRESHOLD"),
		BreakerCooldown:             getDuration("BREAKER_COOLDOWN"),
		BreakerIntervalCounter:      getDuration("BREAKER_INTERVAL_COUNTER"),
	}
}
