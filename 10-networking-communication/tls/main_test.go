// ES: Pruebas unitarias de handshake TLS mutuo (mTLS) verificando certificados X.509 de servidor y cliente contra una CA efimera.
// EN: Unit tests for mutual TLS (mTLS) handshakes verifying server and client X.509 certificates against an ephemeral CA.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ES: makeTestCertificate genera un par de claves ECDSA y firma un certificado X.509 para servidor o cliente con la CA dada.
// EN: makeTestCertificate generates an ECDSA key pair and signs a server or client X.509 certificate using the given CA.
func makeTestCertificate(t *testing.T, ca *x509.Certificate, caKey *ecdsa.PrivateKey, serial int64, usage x509.ExtKeyUsage) tls.Certificate {
	t.Helper()
	// ES: Generamos la clave privada P-256 y definimos la vigencia y uso extendido del certificado.
	// EN: Generate a P-256 private key and configure certificate validity window and extended key usage.
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
	}
	if usage == x509.ExtKeyUsageServerAuth {
		template.DNSNames = []string{"localhost"}
	}
	// ES: Emitimos el certificado DER firmado por la CA y empaquetamos certificado y clave en bloques PEM.
	// EN: Issue the CA-signed DER certificate and package both certificate and key into PEM blocks.
	der, err := x509.CreateCertificate(rand.Reader, template, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	certificate, err := tls.X509KeyPair(certificatePEM, keyPEM)
	if err != nil {
		t.Fatalf("load key pair: %v", err)
	}
	return certificate
}

// ES: TestMutualTLS exige certificado de cliente valido y verifica autenticacion bidireccional con una CA de pruebas.
// EN: TestMutualTLS enforces a valid client certificate and verifies bidirectional authentication against a test CA.
func TestMutualTLS(t *testing.T) {
	// ES: Construimos la autoridad certificadora raiz autofirmada y el pool de confianza compartido.
	// EN: Build the self-signed root certificate authority and the shared trust pool.
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate CA key: %v", err)
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create CA certificate: %v", err)
	}
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("parse CA certificate: %v", err)
	}
	trustedCA := x509.NewCertPool()
	trustedCA.AddCert(ca)
	serverCertificate := makeTestCertificate(t, ca, caKey, 2, x509.ExtKeyUsageServerAuth)
	clientCertificate := makeTestCertificate(t, ca, caKey, 3, x509.ExtKeyUsageClientAuth)

	// ES: Levantamos un servidor HTTPS local que exige certificado de cliente firmado por trustedCA.
	// EN: Start a local HTTPS server requiring a client certificate signed by trustedCA.
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("mutual TLS"))
	}))
	server.TLS = &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{serverCertificate},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    trustedCA,
	}
	server.StartTLS()
	defer server.Close()

	// ES: Configuramos el cliente HTTP con su certificado mTLS y ejecutamos una peticion GET verificada.
	// EN: Configure the HTTP client with its mTLS certificate and execute a verified GET request.
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
		MinVersion:   tls.VersionTLS12,
		RootCAs:      trustedCA,
		Certificates: []tls.Certificate{clientCertificate},
		ServerName:   "localhost",
	}}}
	defer client.CloseIdleConnections()

	response, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("GET over mutual TLS: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
}
