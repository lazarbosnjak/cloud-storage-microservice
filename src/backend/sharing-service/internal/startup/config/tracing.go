package config

import configReader "common/config"

type tracing struct {
	OTLPEndpoint string
	Servicename  string
}

func newTracingConfig(conf *configReader.CommonConfigHelper) *tracing {
	return &tracing{
		OTLPEndpoint: conf.ReadString("TRACING_OTLP_ENDPOINT"),
		Servicename:  conf.ReadString("TRACING_SERVICE_NAME"),
	}
}
