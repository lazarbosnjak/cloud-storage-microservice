package config

type TLSConfigFiles struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

func loadTLSConfigFiles() TLSConfigFiles {
	return TLSConfigFiles{
		CertFile: getString("TLS_CERT_FILE"),
		KeyFile:  getString("TLS_KEY_FILE"),
		CAFile:   getString("TLS_CA_FILE"),
	}
}
