// ES: API HTTP del commit log protegida con mTLS (TLS 1.3), PKI efímera en memoria y ACL por CommonName.
// EN: Commit log HTTP API secured with mTLS (TLS 1.3), in-memory ephemeral PKI, and CommonName ACLs.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"time"
)

// ES: Action representa un permiso atómico dentro de la lista de control de acceso del commit log.
// EN: Action represents an atomic permission within the commit log access control list.
type Action string

// ES: Acciones autorizables sobre el log distribuido para escritura y lectura de registros.
// EN: Authorizable actions on the distributed log for producing and consuming records.
const (
	ActionProduce Action = "produce"
	ActionConsume Action = "consume"
)

// ES: ACL aplica autorización deny-by-default basada en el Subject.CommonName del certificado X.509.
// EN: ACL enforces deny-by-default authorization keyed by the X.509 certificate Subject.CommonName.
type ACL struct {
	rules map[string]map[Action]bool
}

// ES: NewACL inicializa una tabla de control de acceso vacía donde toda operación se deniega por omisión.
// EN: NewACL initializes an empty access control table where all actions are denied by default.
func NewACL() *ACL {
	return &ACL{rules: make(map[string]map[Action]bool)}
}

// ES: Grant concede explícitamente una o más acciones al CommonName indicado.
// EN: Grant explicitly grants one or more actions to the specified CommonName.
func (a *ACL) Grant(commonName string, actions ...Action) {
	if a.rules[commonName] == nil {
		a.rules[commonName] = make(map[Action]bool)
	}
	for _, act := range actions {
		a.rules[commonName][act] = true
	}
}

// ES: Allowed informa si commonName posee autorización explícita para ejecutar action.
// EN: Allowed reports whether commonName holds explicit permission to perform action.
func (a *ACL) Allowed(commonName string, action Action) bool {
	if commonName == "" {
		return false
	}
	return a.rules[commonName][action]
}

// ES: peerCommonName extrae el CommonName del certificado de cliente verificado en la conexión TLS.
// EN: peerCommonName extracts the CommonName from the verified client certificate on the TLS connection.
func peerCommonName(r *http.Request) (string, error) {
	// ES: Rechaza conexiones sin estado TLS o sin cadena de certificados de par verificada.
	// EN: Reject requests lacking TLS state or a verified peer certificate chain.
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return "", errors.New("missing verified client certificate")
	}

	// ES: Exige que el certificado hoja contenga un Subject.CommonName no vacío.
	// EN: Require the leaf certificate to carry a non-empty Subject.CommonName.
	cn := r.TLS.PeerCertificates[0].Subject.CommonName
	if cn == "" {
		return "", errors.New("client certificate has empty CommonName")
	}
	return cn, nil
}

// ES: produceRequest representa la carga JSON enviada para anexar un registro al log.
// EN: produceRequest represents the JSON payload submitted to append a record to the log.
type produceRequest struct {
	Record string `json:"record"`
}

// ES: produceResponse devuelve el offset secuencial asignado al registro recién producido.
// EN: produceResponse returns the sequential offset assigned to the newly produced record.
type produceResponse struct {
	Offset uint64 `json:"offset"`
}

// ES: consumeResponse devuelve un registro leído junto con su offset posicional.
// EN: consumeResponse returns a consumed record alongside its positional offset.
type consumeResponse struct {
	Offset uint64 `json:"offset"`
	Record string `json:"record"`
}

// ES: NewLogAPIHandler expone POST /records y GET /records/{offset} exigiendo identidad mTLS y permiso ACL.
// EN: NewLogAPIHandler serves POST /records and GET /records/{offset} enforcing mTLS identity and ACL rules.
func NewLogAPIHandler(store *SegmentedLog, acl *ACL) http.Handler {
	mux := http.NewServeMux()

	// ES: Construye middleware que autentica el CommonName mTLS y verifica la acción requerida en la ACL.
	// EN: Build middleware that authenticates the mTLS CommonName and checks the required action against ACL.
	requirePerm := func(required Action, next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			cn, err := peerCommonName(r)
			if err != nil {
				writeAPIJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthenticated mTLS peer"})
				return
			}
			if !acl.Allowed(cn, required) {
				writeAPIJSON(w, http.StatusForbidden, map[string]string{
					"error":     "forbidden by ACL",
					"principal": cn,
					"action":    string(required),
				})
				return
			}
			next(w, r)
		}
	}

	// ES: Registra el endpoint de escritura append-only protegido por ActionProduce.
	// EN: Register the append-only produce endpoint guarded by ActionProduce.
	mux.HandleFunc("POST /records", requirePerm(ActionProduce, func(w http.ResponseWriter, r *http.Request) {
		var req produceRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeAPIJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
			return
		}
		offset, err := store.Append([]byte(req.Record))
		if err != nil {
			writeAPIJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to append record"})
			return
		}
		writeAPIJSON(w, http.StatusCreated, produceResponse{Offset: offset})
	}))

	// ES: Registra el endpoint de lectura indexada por offset protegido por ActionConsume.
	// EN: Register the offset-indexed consume endpoint guarded by ActionConsume.
	mux.HandleFunc("GET /records/{offset}", requirePerm(ActionConsume, func(w http.ResponseWriter, r *http.Request) {
		offset, err := strconv.ParseUint(r.PathValue("offset"), 10, 64)
		if err != nil {
			writeAPIJSON(w, http.StatusBadRequest, map[string]string{"error": "offset must be an unsigned integer"})
			return
		}
		data, err := store.Read(offset)
		if err != nil {
			if errors.Is(err, ErrOffsetOutOfRange) {
				writeAPIJSON(w, http.StatusNotFound, map[string]string{"error": "offset not found"})
				return
			}
			writeAPIJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to read record"})
			return
		}
		writeAPIJSON(w, http.StatusOK, consumeResponse{
			Offset: offset,
			Record: string(data),
		})
	}))

	return mux
}

// ES: writeAPIJSON escribe encabezados JSON, estado HTTP y codifica la carga de respuesta.
// EN: writeAPIJSON writes JSON headers, HTTP status, and encodes the response payload.
func writeAPIJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// ES: EphemeralPKI agrupa una CA raíz en memoria y certificados firmados para servidor y clientes mTLS.
// EN: EphemeralPKI bundles an in-memory root CA and signed certificates for server and mTLS clients.
type EphemeralPKI struct {
	CACert     *x509.Certificate
	CAKey      *ecdsa.PrivateKey
	CAPool     *x509.CertPool
	ServerCert tls.Certificate
	WriterCert tls.Certificate
	ReaderCert tls.Certificate
}

// ES: GenerateEphemeralPKI genera una jerarquía X.509 ECDSA P-256 en memoria sin persistir claves privadas.
// EN: GenerateEphemeralPKI builds an in-memory ECDSA P-256 X.509 hierarchy without persisting private keys.
func GenerateEphemeralPKI() (*EphemeralPKI, error) {
	// ES: Genera el par de claves de la autoridad certificadora y autofirma el certificado raíz.
	// EN: Generate the certificate authority key pair and self-sign the root CA certificate.
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "artesanal-distributed-log-ca"},
		NotBefore:             now.Add(-5 * time.Minute),
		NotAfter:              now.Add(2 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		return nil, err
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(caCert)

	// ES: Emite certificados hoja separados para el servidor TLS y los clientes writer y reader.
	// EN: Issue distinct leaf certificates for the TLS server and the writer and reader clients.
	serverCert, err := issueSignedCert(caCert, caKey, 2, "distributed-log-server", x509.ExtKeyUsageServerAuth)
	if err != nil {
		return nil, err
	}
	writerCert, err := issueSignedCert(caCert, caKey, 3, "writer-client", x509.ExtKeyUsageClientAuth)
	if err != nil {
		return nil, err
	}
	readerCert, err := issueSignedCert(caCert, caKey, 4, "reader-client", x509.ExtKeyUsageClientAuth)
	if err != nil {
		return nil, err
	}

	return &EphemeralPKI{
		CACert:     caCert,
		CAKey:      caKey,
		CAPool:     pool,
		ServerCert: serverCert,
		WriterCert: writerCert,
		ReaderCert: readerCert,
	}, nil
}

// ES: issueSignedCert crea y firma con la CA un certificado hoja X.509 para servidor o cliente.
// EN: issueSignedCert creates and CA-signs an X.509 leaf certificate for server or client usage.
func issueSignedCert(ca *x509.Certificate, caKey *ecdsa.PrivateKey, serial int64, cn string, usage x509.ExtKeyUsage) (tls.Certificate, error) {
	// ES: Genera clave privada efímera P-256 y configura vigencia corta con SAN localhost para servidor.
	// EN: Generate an ephemeral P-256 private key and short validity window with localhost SANs for servers.
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    now.Add(-5 * time.Minute),
		NotAfter:     now.Add(2 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
	}
	if usage == x509.ExtKeyUsageServerAuth {
		tmpl.DNSNames = []string{"localhost"}
		tmpl.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
	}

	// ES: Firma el certificado DER y ensambla el tls.Certificate codificado en PEM en memoria.
	// EN: Sign the DER certificate and assemble the PEM-encoded tls.Certificate in memory.
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.X509KeyPair(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}),
	)
}

// ES: ServerTLSConfig construye la configuración TLS 1.3 exigiendo certificado cliente verificado (mTLS).
// EN: ServerTLSConfig builds the TLS 1.3 configuration requiring a verified client certificate (mTLS).
func (p *EphemeralPKI) ServerTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{p.ServerCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    p.CAPool,
	}
}

// ES: NewMTLSClient construye un cliente HTTP autenticado mediante el certificado X.509 indicado.
// EN: NewMTLSClient builds an HTTP client authenticated with the provided X.509 client certificate.
func (p *EphemeralPKI) NewMTLSClient(clientCert tls.Certificate) *http.Client {
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion:   tls.VersionTLS13,
				RootCAs:      p.CAPool,
				Certificates: []tls.Certificate{clientCert},
				ServerName:   "localhost",
			},
		},
	}
}
