package startup

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

var allowedOrigins = map[string]bool{
	"https://localhost:4200": true,
	"https://localhost:9443": true,
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin != "" && allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, OPTIONS, HEAD")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, If-None-Match, Authorization, x-amz-date, x-amz-content-sha256, x-amz-signature, x-amz-credential, x-amz-algorithm, x-amz-security-token")
			w.Header().Set("Access-Control-Expose-Headers", "Etag, Content-Length, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "3600")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) newSiloProxyServer() (*http.Server, error) {
	target, err := url.Parse("https://" + s.config.SiloInternalEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse silo internal endpoint: %w", err)
	}

	caCert, err := os.ReadFile(s.config.TLSConfigFiles.CAFile)
	if err != nil {
		return nil, fmt.Errorf("read CA cert: %w", err)
	}
	caPool := x509.NewCertPool()
	caPool.AppendCertsFromPEM(caCert)

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:    caPool,
			MinVersion: tls.VersionTLS12,
		},
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.Host = pr.In.Host
		},
		Transport: transport,
	}

	cert, err := tls.LoadX509KeyPair(
		s.config.TLSConfigFiles.CertFile,
		s.config.TLSConfigFiles.KeyFile,
	)
	if err != nil {
		return nil, fmt.Errorf("tlsconfig: load key pair: %w", err)
	}

	return &http.Server{
		Addr:    ":" + s.config.SiloProxyPort,
		Handler: corsMiddleware(proxy),
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		},
	}, nil
}
