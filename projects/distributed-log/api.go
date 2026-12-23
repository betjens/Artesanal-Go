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

// Action representa un permiso de la lista de control de acceso (ACL) del commit log.
type Action string

const (
	ActionProduce Action = "produce"
	ActionConsume Action = "consume"
)

// ACL gestiona autorizacion deny-by-default basada en el Subject.CommonName del certificado X.509.
type ACL struct {
	rules map[string]map[Action]bool
}

// NewACL inicializa una tabla de permisos vacia (todo denegado por omision).
func NewACL() *ACL {
	return &ACL{rules: make(map[string]map[Action]bool)}
}

// Grant concede una o mas acciones al CommonName especificado.
func (a *ACL) Grant(commonName string, actions ...Action) {
	if a.rules[commonName] == nil {
		a.rules[commonName] = make(map[Action]bool)
	}
	for _, act := range actions {
		a.rules[commonName][act] = true
	}
}

// Allowed comprueba si commonName tiene permiso explicito para ejecutar action.
func (a *ACL) Allowed(commonName string, action Action) bool {
	if commonName == "" {
		return false
	}
	return a.rules[commonName][action]
}

func peerCommonName(r *http.Request) (string, error) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return "", errors.New("missing verified client certificate")
	}
	cn := r.TLS.PeerCertificates[0].Subject.CommonName
	if cn == "" {
		return "", errors.New("client certificate has empty CommonName")
	}
	return cn, nil
}

type produceRequest struct {
	Record string `json:"record"`
}

type produceResponse struct {
	Offset uint64 `json:"offset"`
}

type consumeResponse struct {
	Offset uint64 `json:"offset"`
	Record string `json:"record"`
}

// NewLogAPIHandler expone POST /records y GET /records/{offset} protegidos por identidad mTLS y ACL.
func NewLogAPIHandler(store *SegmentedLog, acl *ACL) http.Handler {
	mux := http.NewServeMux()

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

func writeAPIJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// EphemeralPKI agrupa una CA raiz en memoria y certificados firmados para servidor y clientes mTLS locales.
type EphemeralPKI struct {
	CACert     *x509.Certificate
	CAKey      *ecdsa.PrivateKey
	CAPool     *x509.CertPool
	ServerCert tls.Certificate
	WriterCert tls.Certificate
	ReaderCert tls.Certificate
}

// GenerateEphemeralPKI construye en memoria una jerarquia X.509 ECDSA P-256 sin escribir claves en el repositorio.
func GenerateEphemeralPKI() (*EphemeralPKI, error) {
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

func issueSignedCert(ca *x509.Certificate, caKey *ecdsa.PrivateKey, serial int64, cn string, usage x509.ExtKeyUsage) (tls.Certificate, error) {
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

// ServerTLSConfig construye la configuracion TLS del servidor exigiendo certificado cliente verificado (mTLS).
func (p *EphemeralPKI) ServerTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{p.ServerCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    p.CAPool,
	}
}

// ClientTLSConfig construye un *http.Client autenticado con el certificado X.509 proporcionado.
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
