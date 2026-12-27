package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"time"
)

const generatedDir = "./generated"

const organization = "pouch inc. ltd. d.o.o. tm"

const (
	apiGateway          = "api-gateway"
	userService         = "user-service"
	authService         = "auth-service"
	fileService         = "file-service"
	siloObjectStore     = "silo"
	notificationService = "notification-service"
	sharingService      = "sharing-service"
	analyticsService    = "analytics-service"
	jaeger              = "jaeger"
	nats                = "nats"
)

func main() {
	if err := os.MkdirAll(generatedDir, 0o755); err != nil {
		panic(err)
	}

	caKey := newKey()
	caTemplate := &x509.Certificate{
		SerialNumber: serialNumber(),
		Subject:      pkix.Name{CommonName: "pouch CA", Organization: []string{organization}},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().AddDate(10, 0, 0),

		IsCA:                  true,
		BasicConstraintsValid: true,
		MaxPathLenZero:        true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	caDER := issue(caTemplate, caTemplate, caKey, caKey)
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		panic(err)
	}
	writePEM("ca", caDER, caKey)

	services := map[string][]string{
		apiGateway:          {apiGateway, "localhost"},
		userService:         {userService},
		authService:         {authService},
		fileService:         {fileService},
		siloObjectStore:     {siloObjectStore, "silo-file-service", "localhost"},
		notificationService: {notificationService},
		sharingService:      {sharingService},
		analyticsService:    {analyticsService},
		jaeger:              {jaeger, "localhost"},
		nats:                {nats, "localhost"},
	}
	for name, dns := range services {
		key := newKey()
		writePEM(name, issue(serverTemplate(name, dns), ca, key, caKey), key)
	}
}

func serverTemplate(name string, dns []string) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: serialNumber(),
		Subject:      pkix.Name{CommonName: name, Organization: []string{organization}},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().AddDate(1, 0, 0),

		IsCA:                  false,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:              dns,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}
}

func issue(template, issuer *x509.Certificate, subject, signer *rsa.PrivateKey) []byte {
	der, err := x509.CreateCertificate(rand.Reader, template, issuer, &subject.PublicKey, signer)
	if err != nil {
		panic(err)
	}
	return der
}

func newKey() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
}

func serialNumber() *big.Int {
	num, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		panic(err)
	}
	return num.Add(num, big.NewInt(1))
}

func writePEM(name string, der []byte, key *rsa.PrivateKey) {
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(generatedDir+"/"+name+".crt", certPEM, 0o644); err != nil {
		panic(err)
	}

	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		panic(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	if err := os.WriteFile(generatedDir+"/"+name+".key", keyPEM, 0o600); err != nil {
		panic(err)
	}
}
