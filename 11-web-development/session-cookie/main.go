// ES: Demuestra gestion de sesiones HTTP en servidor mediante cookies opacas con flags HttpOnly, Secure y SameSite.
// EN: Demonstrates server-side HTTP session management using opaque cookies with HttpOnly, Secure, and SameSite flags.
package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"artesanal-go/internal/envfile"
)

// ES: sessionCookieName define el nombre de la cookie que transporta el identificador opaco de sesion.
// EN: sessionCookieName defines the cookie name carrying the opaque session identifier.
const sessionCookieName = "artesanal_session"

// ES: session guarda una identidad ya autenticada y su fecha de expiracion en el servidor.
// EN: session stores an authenticated identity and its server-side expiration timestamp.
type session struct {
	user      string
	expiresAt time.Time
}

// ES: sessionStore protege las sesiones activas en memoria con un mutex y controla el flag Secure.
// EN: sessionStore protects active in-memory sessions with a mutex and controls the Secure cookie flag.
type sessionStore struct {
	mu       sync.Mutex
	sessions map[string]session
	secure   bool
}

// ES: newSessionStore crea un almacen de sesiones vacio configurando si la cookie exige HTTPS.
// EN: newSessionStore creates an empty session store configuring whether the cookie requires HTTPS.
func newSessionStore(secure bool) *sessionStore {
	return &sessionStore{sessions: make(map[string]session), secure: secure}
}

// ES: create genera un identificador aleatorio de 256 bits, guarda la sesion y envia la cookie al cliente.
// EN: create generates a 256-bit random identifier, stores the session, and sends the cookie to the client.
func (store *sessionStore) create(w http.ResponseWriter, user string) error {
	// ES: Generar 32 bytes criptograficamente aleatorios y registrar la sesion con TTL de 30 minutos.
	// EN: Generate 32 cryptographically random bytes and record the session with a 30-minute TTL.
	var tokenBytes [32]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes[:])
	expiresAt := time.Now().Add(30 * time.Minute)
	store.mu.Lock()
	store.sessions[token] = session{user: user, expiresAt: expiresAt}
	store.mu.Unlock()

	// ES: Emitir cookie HttpOnly y SameSite=Lax para mitigar robo por XSS y envio cruzado CSRF.
	// EN: Issue an HttpOnly and SameSite=Lax cookie to mitigate XSS theft and cross-site CSRF sending.
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   store.secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
	})
	return nil
}

// ES: get devuelve la identidad asociada a una cookie valida y no expirada.
// EN: get returns the identity associated with a valid, non-expired session cookie.
func (store *sessionStore) get(r *http.Request) (string, bool) {
	// ES: Extraer la cookie de la peticion y verificar vigencia en el almacen en memoria.
	// EN: Extract the request cookie and verify its validity in the in-memory store.
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return "", false
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	value, found := store.sessions[cookie.Value]
	if !found || time.Now().After(value.expiresAt) {
		delete(store.sessions, cookie.Value)
		return "", false
	}
	return value.user, true
}

// ES: delete elimina la sesion del servidor y expira inmediatamente la cookie del cliente.
// EN: delete removes the server-side session and immediately expires the client cookie.
func (store *sessionStore) delete(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		store.mu.Lock()
		delete(store.sessions, cookie.Value)
		store.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   store.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// ES: handler expone el ciclo de vida completo de una sesion mediante POST, GET y DELETE /session.
// EN: handler exposes the full session lifecycle through POST, GET, and DELETE /session.
func handler(store *sessionStore) http.Handler {
	mux := http.NewServeMux()

	// ES: POST /session valida un unico objeto JSON con usuario no vacio y emite la cookie de sesion.
	// EN: POST /session validates a single JSON object with a non-empty user and issues the session cookie.
	mux.HandleFunc("POST /session", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			User string `json:"user"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil || strings.TrimSpace(input.User) == "" {
			http.Error(w, "valid user is required", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
			return
		}
		if err := store.create(w, strings.TrimSpace(input.User)); err != nil {
			http.Error(w, "could not create session", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})

	// ES: GET /session consulta la identidad activa o responde 401 si no existe o expiro.
	// EN: GET /session queries the active identity or responds with 401 if missing or expired.
	mux.HandleFunc("GET /session", func(w http.ResponseWriter, r *http.Request) {
		user, found := store.get(r)
		if !found {
			http.Error(w, "session not found", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"user": user})
	})

	// ES: DELETE /session invalida la sesion en servidor y borra la cookie en el navegador.
	// EN: DELETE /session invalidates the server session and clears the browser cookie.
	mux.HandleFunc("DELETE /session", func(w http.ResponseWriter, r *http.Request) {
		store.delete(w, r)
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// ES: main inicia el servidor de sesiones en localhost con configuracion de entorno y timeouts explicitos.
// EN: main starts the localhost session server with environment configuration and explicit timeouts.
func main() {
	// ES: Cargar variables desde .env si existe y configurar politica Secure e instancia http.Server.
	// EN: Load variables from .env if present and configure Secure policy and http.Server instance.
	if err := envfile.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	secureCookie := os.Getenv("COOKIE_SECURE") == "true"
	server := &http.Server{
		Addr:              ":8081",
		Handler:           handler(newSessionStore(secureCookie)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
