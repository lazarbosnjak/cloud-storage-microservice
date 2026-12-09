package config

type TLSConfigFiles struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

func loadTLSConfigFiles() TLSConfigFiles {
	return TLSConfigFiles{
		CertFile: get("TLS_CERT_FILE"),
		KeyFile:  get("TLS_KEY_FILE"),
		CAFile:   get("TLS_CA_FILE"),
	}
}
