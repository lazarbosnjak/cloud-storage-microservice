package config

import configReader "common/config"

type TLSConfigFiles struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

func loadTLSConfigFiles(conf *configReader.CommonConfigHelper) TLSConfigFiles {
	return TLSConfigFiles{
		CertFile: conf.ReadString("TLS_CERT_FILE"),
		KeyFile:  conf.ReadString("TLS_KEY_FILE"),
		CAFile:   conf.ReadString("TLS_CA_FILE"),
	}
}
