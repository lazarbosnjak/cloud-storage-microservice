package config

type TLSConfigFiles struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

func loadTLSConfigFiles() TLSConfigFiles {
	return TLSConfigFiles{
		CertFile: getEnv("TLS_CERT_FILE"),
		KeyFile:  getEnv("TLS_KEY_FILE"),
		CAFile:   getEnv("TLS_CA_FILE"),
	}
}
