package startup

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func (s *Server) newSiloProxyServer() (*http.Server, error) {
	target, err := url.Parse("http://" + s.config.SiloInternalEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parse silo internal endpoint: %w", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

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
