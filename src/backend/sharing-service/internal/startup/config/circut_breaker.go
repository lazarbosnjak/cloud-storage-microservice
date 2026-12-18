package config

import "time"

type circutBreaker struct {
	DefaultGlobalRequestTimeout time.Duration
	BreakerFailureThreshold     uint
	BreakerCooldown             time.Duration
	BreakerIntervalCounter      time.Duration
}

func loadCircutBreaker() circutBreaker {
	return circutBreaker{
		DefaultGlobalRequestTimeout: getDuration("DEFAULT_GLOBAL_REQUEST_TIMEOUT"),
		BreakerFailureThreshold:     uint(getUInt("BREAKER_FAILURE_THRESHOLD")),
		BreakerCooldown:             getDuration("BREAKER_COOLDOWN"),
		BreakerIntervalCounter:      getDuration("BREAKER_INTERVAL_COUNTER"),
	}
}
