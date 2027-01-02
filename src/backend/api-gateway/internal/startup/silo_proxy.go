package startup

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

var allowedOrigins = map[string]bool{
	"http://localhost:4200": true,
}

func setCorsHeaders(header http.Header, origin string) {
	if origin == "" || !allowedOrigins[origin] {
		return
	}

	header.Set("Access-Control-Allow-Origin", origin)
	header.Set("Access-Control-Allow-Credentials", "true")
}

func corsPreflightMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			origin := r.Header.Get("Origin")
			if origin != "" && allowedOrigins[origin] {
				h := w.Header()
				setCorsHeaders(h, origin)
				h.Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, OPTIONS, HEAD")
				h.Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, If-None-Match, Authorization, x-amz-date, x-amz-content-sha256, x-amz-signature, x-amz-credential, x-amz-algorithm, x-amz-security-token")
				h.Set("Access-Control-Max-Age", "3600")
				h.Set("Vary", "Origin")
			}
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
		ModifyResponse: func(response *http.Response) error {
			if response.Request != nil {
				setCorsHeaders(response.Header, response.Request.Header.Get("Origin"))
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			setCorsHeaders(w.Header(), r.Header.Get("Origin"))
			log.Printf("http: proxy error: %v", err)
			w.WriteHeader(http.StatusBadGateway)
		},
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
		Handler: corsPreflightMiddleware(proxy),
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		},
	}, nil
}
