package config

// type TLSConfig struct {
// 	APIGateway          TLSConfigFiles
// 	UserService         TLSConfigFiles
// 	AuthService         TLSConfigFiles
// 	NotificationService TLSConfigFiles
// 	FileService         TLSConfigFiles
// }

type TLSConfigFiles struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

// func loadTLSConfig() TLSConfig {
// 	return TLSConfig{
// 		APIGateway:          TLSConfigFiles{},
// 		UserService:         TLSConfigFiles{},
// 		AuthService:         TLSConfigFiles{},
// 		NotificationService: TLSConfigFiles{},
// 		FileService:         TLSConfigFiles{},
// 	}
// }

func loadTLSConfigFiles() TLSConfigFiles {
	return TLSConfigFiles{
		CertFile: getString("TLS_CERT_FILE"),
		KeyFile:  getString("TLS_KEY_FILE"),
		CAFile:   getString("TLS_CA_FILE"),
	}
}
