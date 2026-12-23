package main

import (
	"errors"
	"fmt"
	"net/http"
)

// Action identifica una operacion protegida por la lista de control de acceso (ACL).
type Action string

const (
	ActionProduce Action = "log:produce"
	ActionConsume Action = "log:consume"
)

// ACLAuthorizer mapea identidades autenticadas (Subject CommonName de mTLS) a permisos granulares.
type ACLAuthorizer struct {
	permissions map[string]map[Action]bool
}

// NewACLAuthorizer crea una tabla ACL con politica deny-by-default (todo lo no listado se rechaza).
func NewACLAuthorizer() *ACLAuthorizer {
	return &ACLAuthorizer{permissions: make(map[string]map[Action]bool)}
}

// Grant otorga explicitamente `action` al sujeto `subject`.
func (acl *ACLAuthorizer) Grant(subject string, actions ...Action) {
	if acl.permissions[subject] == nil {
		acl.permissions[subject] = make(map[Action]bool)
	}
	for _, act := range actions {
		acl.permissions[subject][act] = true
	}
}

// Allowed devuelve true unicamente si `subject` posee una regla explicita para `action`.
func (acl *ACLAuthorizer) Allowed(subject string, action Action) bool {
	if subject == "" {
		return false
	}
	return acl.permissions[subject][action]
}

// VerifiedPeerCommonName extrae la identidad X.509 verificada por el handshake mTLS.
func VerifiedPeerCommonName(r *http.Request) (string, error) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return "", errors.New("missing verified peer certificate")
	}
	cn := r.TLS.PeerCertificates[0].Subject.CommonName
	if cn == "" {
		return "", errors.New("empty certificate CommonName")
	}
	return cn, nil
}

// NewProtectedLogHandler exige identidad mTLS verificada y aplica ACL distinta para POST (produce) y GET (consume).
func NewProtectedLogHandler(acl *ACLAuthorizer) http.Handler {
	var records []string
	mux := http.NewServeMux()

	authorize := func(required Action, next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			principal, err := VerifiedPeerCommonName(r)
			if err != nil {
				http.Error(w, "unauthenticated peer", http.StatusUnauthorized)
				return
			}
			if !acl.Allowed(principal, required) {
				http.Error(w, "forbidden by ACL", http.StatusForbidden)
				return
			}
			next(w, r, principal)
		}
	}

	mux.HandleFunc("POST /records", authorize(ActionProduce, func(w http.ResponseWriter, r *http.Request, principal string) {
		msg := r.URL.Query().Get("msg")
		records = append(records, principal+":"+msg)
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintf(w, "produced=%d", len(records))
	}))

	mux.HandleFunc("GET /records", authorize(ActionConsume, func(w http.ResponseWriter, _ *http.Request, _ string) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "count=%d", len(records))
	}))

	return mux
}

func main() {
	acl := NewACLAuthorizer()
	acl.Grant("writer-svc", ActionProduce, ActionConsume)
	acl.Grant("reader-svc", ActionConsume)
	fmt.Printf("writer-produce=%t reader-produce=%t reader-consume=%t\n",
		acl.Allowed("writer-svc", ActionProduce),
		acl.Allowed("reader-svc", ActionProduce),
		acl.Allowed("reader-svc", ActionConsume))
}
