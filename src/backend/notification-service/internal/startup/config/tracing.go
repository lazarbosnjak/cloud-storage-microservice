package config

type tracing struct {
	OTLPEndpoint string
	Servicename  string
}

func newTracingConfig() *tracing {
	return &tracing{
		OTLPEndpoint: getString("TRACING_OTLP_ENDPOINT"),
		Servicename:  getString("TRACING_SERVICE_NAME"),
	}
}
