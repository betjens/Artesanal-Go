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

const sessionCookieName = "artesanal_session"

// session guarda una identidad ya autenticada y su fecha de expiracion.
type session struct {
	user      string
	expiresAt time.Time
}

// sessionStore protege las sesiones en memoria con un mutex.
type sessionStore struct {
	mu       sync.Mutex
	sessions map[string]session
	secure   bool
}

// newSessionStore crea un almacen vacio.
func newSessionStore(secure bool) *sessionStore {
	return &sessionStore{sessions: make(map[string]session), secure: secure}
}

// create genera un identificador aleatorio, guarda la sesion y envia una cookie.
func (store *sessionStore) create(w http.ResponseWriter, user string) error {
	var tokenBytes [32]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes[:])
	expiresAt := time.Now().Add(30 * time.Minute)
	store.mu.Lock()
	store.sessions[token] = session{user: user, expiresAt: expiresAt}
	store.mu.Unlock()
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

// get devuelve la identidad asociada a una cookie valida y no expirada.
func (store *sessionStore) get(r *http.Request) (string, bool) {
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

// delete elimina la sesion del servidor y expira la cookie del cliente.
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

// handler expone el ciclo de vida de una sesion con POST, GET y DELETE.
func handler(store *sessionStore) http.Handler {
	mux := http.NewServeMux()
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
	mux.HandleFunc("GET /session", func(w http.ResponseWriter, r *http.Request) {
		user, found := store.get(r)
		if !found {
			http.Error(w, "session not found", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"user": user})
	})
	mux.HandleFunc("DELETE /session", func(w http.ResponseWriter, r *http.Request) {
		store.delete(w, r)
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// main inicia el ejemplo de sesiones en localhost con timeouts explicitos.
func main() {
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
