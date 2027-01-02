package config

import (
	"time"

	"auth-service/internal/domain"
	configReader "common/config"
)

type Lockout struct {
	Treshold     int
	BaseDuration time.Duration
	MaxDuration  time.Duration
	ResetWindow  time.Duration
}

func loadToken(conf *configReader.CommonConfigHelper) domain.Token {
	return domain.Token{
		PrivateKeyPath:     conf.ReadString("JWT_PRIVATE_KEY_PATH"),
		KeyID:              conf.ReadString("JWT_KEY_ID"),
		Issuer:             conf.ReadString("JWT_ISSUER"),
		Audience:           conf.ReadString("JWT_AUDIENCE"),
		AccessTTL:          conf.ReadDuration("ACCESS_TOKEN_TTL"),
		RefreshIdleTTL:     conf.ReadDuration("REFRESH_TOKEN_IDLE_TTL"),
		RefreshAbsoluteTTL: conf.ReadDuration("REFRESH_TOKEN_ABSOLUTE_TTL"),
		RefreshReuseGrace:  conf.ReadDuration("REFRESH_REUSE_GRACE"),
		CleanupInterval:    conf.ReadDuration("REFRESH_CLEANUP_INTERVAL"),
	}
}

func loadLockout(conf *configReader.CommonConfigHelper) Lockout {
	return Lockout{
		Treshold:     conf.ReadInteger("LOCKOUT_TRESHOLD"),
		BaseDuration: conf.ReadDuration("LOCKOUT_BASE_DURATION"),
		MaxDuration:  conf.ReadDuration("LOCKOUT_MAX_DURATION"),
		ResetWindow:  conf.ReadDuration("LOCKOUT_RESET_WINDOW"),
	}
}
