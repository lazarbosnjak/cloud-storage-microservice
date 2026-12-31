package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"auth-service/internal/domain"
	configReader "common/config"
)

type Postgres struct {
	User     string
	Password string
	DB       string
	Host     string
	Port     string

	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
	PingTimeout       time.Duration
}

type Argon2id struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint32
	SaltLength  uint32
	KeyLength   uint32
}

type CredentialPolicy struct {
	MaxEmailLength    uint8
	MinPasswordLength uint8
	MaxPasswordLength uint8
	MaxPasswordAge    time.Duration
}

type VerificationToken struct {
	ExpiresIn              time.Duration
	PasswordResetExpiresIn time.Duration
	MagicLinkExpiresIn     time.Duration
}

func (v VerificationToken) ExpiresInFor(reason domain.VerificationTokenReason) time.Duration {
	switch reason {
	case domain.PasswordReset:
		return v.PasswordResetExpiresIn
	case domain.MagicLink:
		return v.MagicLinkExpiresIn
	default:
		return v.ExpiresIn
	}
}

type Service struct {
	GRPCPort                string
	GracefulShutdownTimeout time.Duration

	AdminEmail    string
	AdminPassword string

	UserServiceGRPCAddr string
	FrontendAddr        string

	DefaultGlobalRequestTimeout time.Duration
	BreakerFailureThreshold     uint
	BreakerCooldown             time.Duration
	BreakerIntervalCounter      time.Duration
}

type OTPPolicy struct {
	OtpTTL             time.Duration
	OtpMaxAttempts     uint8
	OtpChallengeLength uint8
}

type Tracing struct {
	ServiceName  string
	OTLPEndpoint string
}

type Config struct {
	Postgres          Postgres
	Argon2id          Argon2id
	CredentialPolicy  CredentialPolicy
	Service           Service
	SMTP              SMTP
	Token             domain.Token
	Lockout           Lockout
	OTPPolicy         OTPPolicy
	VerificationToken VerificationToken
	Tracing           Tracing
	TLSConfigFiles    TLSConfigFiles
}

func Load() (*Config, error) {
	conf := configReader.NewConfigHandler(*slog.Default())

	cfg := Config{
		Postgres: Postgres{
			User:     conf.ReadString("POSTGRES_USER"),
			Password: conf.ReadString("POSTGRES_PASSWORD"),
			DB:       conf.ReadString("POSTGRES_DB"),
			Host:     conf.ReadString("POSTGRES_HOST"),
			Port:     conf.ReadString("POSTGRES_PORT"),

			MaxConns:          int32(conf.ReadInteger("MAX_CONNECTIONS")),
			MinConns:          int32(conf.ReadInteger("MIN_CONNECTIONS")),
			MaxConnLifetime:   conf.ReadDuration("MAX_CONNECTION_LIFETIME"),
			MaxConnIdleTime:   conf.ReadDuration("MAX_CONNECTION_IDLE_TIME"),
			HealthCheckPeriod: conf.ReadDuration("HEALTH_CHECK_PERIOD"),
			PingTimeout:       conf.ReadDuration("PING_TIMEOUT"),
		},
		Argon2id: Argon2id{
			Memory:      conf.ReadUint32("ARGON2ID_MEMORY_KIBIBYTES"),
			Iterations:  conf.ReadUint32("ARGON2ID_ITERATIONS"),
			Parallelism: conf.ReadUint32("ARGON2ID_PARALLELISM"),
			SaltLength:  conf.ReadUint32("ARGON2ID_SALT_LENGTH"),
			KeyLength:   conf.ReadUint32("ARGON2ID_KEY_LENGTH"),
		},
		CredentialPolicy: CredentialPolicy{
			MaxEmailLength:    uint8(conf.ReadUint32("CREDENTIAL_MAX_EMAIL_LENGTH")),
			MinPasswordLength: uint8(conf.ReadUint32("CREDENTIAL_MIN_PASSWORD_LENGTH")),
			MaxPasswordLength: uint8(conf.ReadUint32("CREDENTIAL_MAX_PASSWORD_LENGTH")),
			MaxPasswordAge:    conf.ReadDuration("CREDENTIAL_MAX_PASSWORD_AGE"),
		},
		Service: Service{
			GRPCPort:                    conf.ReadString("GRPC_PORT"),
			GracefulShutdownTimeout:     conf.ReadDuration("GRACEFUL_SHUTDOWN_TIMEOUT"),
			AdminEmail:                  conf.ReadString("ADMIN_EMAIL"),
			AdminPassword:               conf.ReadString("ADMIN_PASSWORD"),
			UserServiceGRPCAddr:         conf.ReadString("USER_SERVICE_GRPC_ADDR"),
			FrontendAddr:                conf.ReadString("FRONTEND_ADDR"),
			DefaultGlobalRequestTimeout: conf.ReadDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT"),
			BreakerFailureThreshold:     uint(conf.ReadUint32("BREAKER_FAILURE_THRESHOLD")),
			BreakerCooldown:             conf.ReadDuration("BREAKER_COOLDOWN"),
			BreakerIntervalCounter:      conf.ReadDuration("BREAKER_INTERVAL_COUNTER"),
		},
		SMTP: SMTP{
			Username: conf.ReadString("SMPT_USERNAME"),
			Password: conf.ReadString("SMPT_PASSWORD"),
			Host:     conf.ReadString("SMPT_HOST"),
			Port:     conf.ReadString("SMPT_PORT"),
		},
		Tracing: Tracing{
			ServiceName:  conf.ReadString("TRACING_SERVICE_NAME"),
			OTLPEndpoint: conf.ReadString("TRACING_OTLP_ENDPOINT"),
		},
		Token:   loadToken(conf),
		Lockout: loadLockout(conf),
		VerificationToken: VerificationToken{
			ExpiresIn:              conf.ReadDuration("VERIFICATION_TOKEN_EXPIRATION"),
			PasswordResetExpiresIn: conf.ReadDuration("PASSWORD_RESET_TOKEN_EXPIRATION"),
			MagicLinkExpiresIn:     conf.ReadDuration("MAGIC_LINK_TOKEN_EXPIRATION"),
		},
		OTPPolicy: OTPPolicy{
			OtpTTL:             conf.ReadDuration("OTP_TTL"),
			OtpMaxAttempts:     uint8(conf.ReadUint32("OTP_MAX_ATTEMPTS")),
			OtpChallengeLength: uint8(conf.ReadUint32("OTP_CHALLENGE_LENGTH")),
		},
		TLSConfigFiles: loadTLSConfigFiles(conf),
	}

	if cfg.Token.RefreshIdleTTL > cfg.Token.RefreshAbsoluteTTL {
		return &Config{}, fmt.Errorf("REFRESH_TOKEN_IDLE_TTL must not exceed REFRESH_TOKEN_ABSOLUTE_TTL")
	}
	if cfg.Lockout.Treshold < 1 {
		return &Config{}, fmt.Errorf("LOCKOUT_TRESHOLD must be at least 1")
	}
	if cfg.Lockout.BaseDuration > cfg.Lockout.MaxDuration {
		return &Config{}, fmt.Errorf("LOCKOUT_BASE_DURATION must not exceed LOCKOUT_MAX_DURATION")
	}

	return &cfg, nil
}

func (p Postgres) GetDataSourceName() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     fmt.Sprintf("%s:%s", p.Host, p.Port),
		Path:     p.DB,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}
