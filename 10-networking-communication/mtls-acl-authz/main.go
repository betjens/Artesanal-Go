// ES: Paquete main que combina autenticacion mutua X.509 (mTLS) con autorizacion granular por listas de control de acceso (ACL).
// EN: Package main combining X.509 mutual authentication (mTLS) with fine-grained Access Control List (ACL) authorization.
package main

import (
	"errors"
	"fmt"
	"net/http"
)

// ES: Action identifica una operacion privilegiada protegida por la tabla ACL.
// EN: Action identifies a privileged operation guarded by the ACL policy table.
type Action string

const (
	// ES: ActionProduce autoriza publicar nuevos registros en el log protegido.
	// EN: ActionProduce authorizes appending new records to the protected log.
	ActionProduce Action = "log:produce"
	// ES: ActionConsume autoriza consultar los registros almacenados en el log protegido.
	// EN: ActionConsume authorizes reading stored records from the protected log.
	ActionConsume Action = "log:consume"
)

// ES: ACLAuthorizer asocia identidades autenticadas (Subject CommonName de mTLS) con acciones permitidas.
// EN: ACLAuthorizer maps authenticated peer identities (mTLS Subject CommonName) to permitted actions.
type ACLAuthorizer struct {
	permissions map[string]map[Action]bool
}

// ES: NewACLAuthorizer crea un autorizador ACL con politica deny-by-default donde todo lo no concedido se deniega.
// EN: NewACLAuthorizer creates an ACL authorizer with a deny-by-default policy where anything ungranted is denied.
func NewACLAuthorizer() *ACLAuthorizer {
	return &ACLAuthorizer{permissions: make(map[string]map[Action]bool)}
}

// ES: Grant concede explicitamente una o mas acciones al sujeto autenticado indicado.
// EN: Grant explicitly grants one or more actions to the specified authenticated subject.
func (acl *ACLAuthorizer) Grant(subject string, actions ...Action) {
	if acl.permissions[subject] == nil {
		acl.permissions[subject] = make(map[Action]bool)
	}
	for _, act := range actions {
		acl.permissions[subject][act] = true
	}
}

// ES: Allowed devuelve true unicamente cuando subject cuenta con un permiso explicito para action.
// EN: Allowed returns true solely when subject holds an explicit permission grant for action.
func (acl *ACLAuthorizer) Allowed(subject string, action Action) bool {
	if subject == "" {
		return false
	}
	return acl.permissions[subject][action]
}

// ES: VerifiedPeerCommonName extrae el CommonName del certificado hoja X.509 presentado durante el handshake mTLS.
// EN: VerifiedPeerCommonName extracts the leaf X.509 certificate CommonName verified during the mTLS handshake.
func VerifiedPeerCommonName(r *http.Request) (string, error) {
	// ES: Verificamos que la conexion provenga de TLS con al menos un certificado de cliente validado.
	// EN: Ensure the request arrived over TLS carrying at least one verified client peer certificate.
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return "", errors.New("missing verified peer certificate")
	}
	cn := r.TLS.PeerCertificates[0].Subject.CommonName
	if cn == "" {
		return "", errors.New("empty certificate CommonName")
	}
	return cn, nil
}

// ES: NewProtectedLogHandler exige identidad mTLS valida y aplica permisos ACL separados para POST y GET /records.
// EN: NewProtectedLogHandler enforces valid mTLS identity and applies distinct ACL permissions to POST and GET /records.
func NewProtectedLogHandler(acl *ACLAuthorizer) http.Handler {
	var records []string
	mux := http.NewServeMux()

	// ES: Middleware interno que autentica el CommonName X.509 y verifica la accion requerida en la ACL.
	// EN: Internal middleware authenticating the X.509 CommonName and enforcing the required ACL action.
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

	// ES: Ruta de escritura protegida por ActionProduce y ruta de lectura protegida por ActionConsume.
	// EN: Write route guarded by ActionProduce and read route guarded by ActionConsume.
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

// ES: main configura reglas ACL de menor privilegio para un servicio escritor y otro lector e imprime sus decisiones.
// EN: main configures least-privilege ACL rules for a writer service and a reader service and prints policy decisions.
func main() {
	// ES: Otorgamos escritura+lectura a writer-svc y solo lectura a reader-svc.
	// EN: Grant produce+consume to writer-svc and consume-only to reader-svc.
	acl := NewACLAuthorizer()
	acl.Grant("writer-svc", ActionProduce, ActionConsume)
	acl.Grant("reader-svc", ActionConsume)
	fmt.Printf("writer-produce=%t reader-produce=%t reader-consume=%t\n",
		acl.Allowed("writer-svc", ActionProduce),
		acl.Allowed("reader-svc", ActionProduce),
		acl.Allowed("reader-svc", ActionConsume))
}
