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

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = transport

	proxy.Rewrite = func(pr *httputil.ProxyRequest) {
		pr.SetURL(target)
		pr.Out.Host = pr.In.Host
	}

	proxy.BufferPool = nil

	return &http.Server{
		Addr:    ":" + s.config.SiloProxyPort,
		Handler: proxy,
	}, nil
}
