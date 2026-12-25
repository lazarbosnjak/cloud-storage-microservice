package config

import "os"

type TLSConfigFiles struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

func loadTLSConfigFiles() TLSConfigFiles {
	return TLSConfigFiles{
		CertFile: os.Getenv("TLS_CERT_FILE"),
		KeyFile:  os.Getenv("TLS_KEY_FILE"),
		CAFile:   os.Getenv("TLS_CA_FILE"),
	}
}
