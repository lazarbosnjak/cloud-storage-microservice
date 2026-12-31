package config

import (
	"time"

	configReader "common/config"
)

type circutBreaker struct {
	DefaultGlobalRequestTimeout time.Duration
	BreakerFailureThreshold     uint
	BreakerCooldown             time.Duration
	BreakerIntervalCounter      time.Duration
}

func loadCircutBreaker(conf *configReader.CommonConfigHelper) circutBreaker {
	return circutBreaker{
		DefaultGlobalRequestTimeout: conf.ReadDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT"),
		BreakerFailureThreshold:     uint(conf.ReadUint32("BREAKER_FAILURE_THRESHOLD")),
		BreakerCooldown:             conf.ReadDuration("BREAKER_COOLDOWN"),
		BreakerIntervalCounter:      conf.ReadDuration("BREAKER_INTERVAL_COUNTER"),
	}
}
