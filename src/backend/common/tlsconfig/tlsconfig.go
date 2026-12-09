// Package tlsconfig builds the mutual-TLS configuration shared by every
// backend service. Each service holds one certificate, signed by the internal
// CA, which it presents both as a gRPC server and as a gRPC client.
package tlsconfig

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"

	"google.golang.org/grpc/credentials"
)

// Files points at the PEM files of one service's identity.
type Files struct {
	CertFile string // the service's certificate
	KeyFile  string // the service's private key
	CAFile   string // the CA that signs every service certificate
}

// ServerConfig returns a TLS config for a gRPC server that only accepts
// clients presenting a certificate signed by the CA.
func ServerConfig(f Files) (*tls.Config, error) {
	cert, pool, err := load(f)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    pool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS13,
	}, nil
}

// ClientConfig returns a TLS config for a gRPC client that presents its own
// certificate and only trusts servers signed by the CA. The server name is
// left empty: gRPC fills it in from the host of the dialed address, which is
// what the certificates' SANs hold.
func ClientConfig(f Files) (*tls.Config, error) {
	cert, pool, err := load(f)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      pool,
		MinVersion:   tls.VersionTLS13,
	}, nil
}

// ServerCredentials wraps ServerConfig for grpc.Creds.
func ServerCredentials(f Files) (credentials.TransportCredentials, error) {
	cfg, err := ServerConfig(f)
	if err != nil {
		return nil, err
	}
	return credentials.NewTLS(cfg), nil
}

// ClientCredentials wraps ClientConfig for grpc.WithTransportCredentials.
func ClientCredentials(f Files) (credentials.TransportCredentials, error) {
	cfg, err := ClientConfig(f)
	if err != nil {
		return nil, err
	}
	return credentials.NewTLS(cfg), nil
}

func load(f Files) (tls.Certificate, *x509.CertPool, error) {
	if f.CertFile == "" || f.KeyFile == "" || f.CAFile == "" {
		return tls.Certificate{}, nil, errors.New("tlsconfig: cert, key and CA files must all be set")
	}

	cert, err := tls.LoadX509KeyPair(f.CertFile, f.KeyFile)
	if err != nil {
		return tls.Certificate{}, nil, fmt.Errorf("tlsconfig: load key pair: %w", err)
	}

	caPEM, err := os.ReadFile(f.CAFile)
	if err != nil {
		return tls.Certificate{}, nil, fmt.Errorf("tlsconfig: read CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return tls.Certificate{}, nil, fmt.Errorf("tlsconfig: no certificates found in %s", f.CAFile)
	}

	return cert, pool, nil
}
