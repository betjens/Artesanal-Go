// ES: Pruebas de integracion en memoria que verifican handshake mTLS real y separacion de permisos ACL por identidad X.509.
// EN: In-memory integration tests verifying real mTLS handshakes and ACL permission enforcement per X.509 identity.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ES: issueCert emite un certificado hoja ECDSA P-256 firmado por la CA de prueba con el CommonName y uso indicados.
// EN: issueCert issues an ECDSA P-256 leaf certificate signed by the test CA with the given CommonName and key usage.
func issueCert(t *testing.T, ca *x509.Certificate, caKey *ecdsa.PrivateKey, serial int64, cn string, usage x509.ExtKeyUsage) tls.Certificate {
	t.Helper()
	// ES: Generamos el par de claves efimero y poblamos la plantilla X.509 del certificado hoja.
	// EN: Generate an ephemeral key pair and populate the leaf X.509 certificate template.
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
	}
	if usage == x509.ExtKeyUsageServerAuth {
		tmpl.DNSNames = []string{"localhost"}
	}
	// ES: Firmamos el certificado con la CA y ensamblamos el tls.Certificate codificado en PEM.
	// EN: Sign the certificate with the CA and assemble the PEM-encoded tls.Certificate.
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}),
	)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

// ES: TestMutualTLSWithACLDistinguishesWriterAndReaderIdentities comprueba mTLS obligatorio junto con autorizacion ACL 201/403/200.
// EN: TestMutualTLSWithACLDistinguishesWriterAndReaderIdentities verifies mandatory mTLS alongside 201/403/200 ACL enforcement.
func TestMutualTLSWithACLDistinguishesWriterAndReaderIdentities(t *testing.T) {
	// ES: Creamos una CA raiz efimera en memoria para emitir certificados de servidor, escritor y lector.
	// EN: Create an ephemeral in-memory root CA to issue server, writer, and reader certificates.
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-root-ca"},
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(caCert)

	serverCert := issueCert(t, caCert, caKey, 2, "log-server", x509.ExtKeyUsageServerAuth)
	writerCert := issueCert(t, caCert, caKey, 3, "writer-svc", x509.ExtKeyUsageClientAuth)
	readerCert := issueCert(t, caCert, caKey, 4, "reader-svc", x509.ExtKeyUsageClientAuth)

	// ES: Configuramos la ACL y levantamos el servidor HTTPS exigiendo RequireAndVerifyClientCert.
	// EN: Configure the ACL policy and start the HTTPS test server enforcing RequireAndVerifyClientCert.
	acl := NewACLAuthorizer()
	acl.Grant("writer-svc", ActionProduce, ActionConsume)
	acl.Grant("reader-svc", ActionConsume)

	server := httptest.NewUnstartedServer(NewProtectedLogHandler(acl))
	server.TLS = &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
	}
	server.StartTLS()
	defer server.Close()

	makeClient := func(cert tls.Certificate) *http.Client {
		return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
			MinVersion:   tls.VersionTLS12,
			RootCAs:      pool,
			Certificates: []tls.Certificate{cert},
			ServerName:   "localhost",
		}}}
	}
	writerClient := makeClient(writerCert)
	defer writerClient.CloseIdleConnections()
	readerClient := makeClient(readerCert)
	defer readerClient.CloseIdleConnections()

	// ES: 1. writer-svc esta autorizado para producir registros (201 Created).
	// EN: 1. writer-svc is authorized to produce records (201 Created).
	resp, err := writerClient.Post(server.URL+"/records?msg=hello", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("writer POST status = %d, want 201", resp.StatusCode)
	}

	// ES: 2. reader-svc supera mTLS con la misma CA, pero la ACL le deniega escritura (403 Forbidden).
	// EN: 2. reader-svc passes mTLS under the same CA, yet the ACL denies producing (403 Forbidden).
	resp, err = readerClient.Post(server.URL+"/records?msg=hack", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("reader POST status = %d, want 403 Forbidden", resp.StatusCode)
	}

	// ES: 3. reader-svc si cuenta con permiso para consumir registros (200 OK).
	// EN: 3. reader-svc does hold permission to consume records (200 OK).
	resp, err = readerClient.Get(server.URL + "/records")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reader GET status = %d, want 200", resp.StatusCode)
	}
}
