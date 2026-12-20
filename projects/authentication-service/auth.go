package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"
)

const passwordIterations = 100000

var errUserExists = errors.New("user already exists")
var errInvalidCredentials = errors.New("invalid credentials")
var errSessionNotFound = errors.New("session not found")

type passwordRecord struct {
	salt []byte
	hash []byte
}

type authSession struct {
	username  string
	expiresAt time.Time
}

type authStore struct {
	mu       sync.Mutex
	users    map[string]passwordRecord
	sessions map[string]authSession
	now      func() time.Time
}

// newAuthStore crea un almacen vacio con reloj reemplazable en pruebas.
func newAuthStore() *authStore {
	return &authStore{users: make(map[string]passwordRecord), sessions: make(map[string]authSession), now: time.Now}
}

// register valida y guarda una contraseña derivada con salt aleatorio.
func (store *authStore) register(username, password string) error {
	username = canonicalUsername(username)
	if !validUsername(username) || len(password) < 8 || len(password) > 1024 {
		return errors.New("username or password is invalid")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, 32)
	if err != nil {
		return err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.users[username]; found {
		return errUserExists
	}
	store.users[username] = passwordRecord{salt: salt, hash: hash}
	return nil
}

// login compara la contraseña y crea una sesión temporal.
func (store *authStore) login(username, password string) (string, error) {
	username = canonicalUsername(username)
	store.mu.Lock()
	record, found := store.users[username]
	store.mu.Unlock()
	if !found {
		return "", errInvalidCredentials
	}
	hash, err := pbkdf2.Key(sha256.New, password, record.salt, passwordIterations, len(record.hash))
	if err != nil || subtle.ConstantTimeCompare(hash, record.hash) != 1 {
		return "", errInvalidCredentials
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(random)
	store.mu.Lock()
	store.sessions[token] = authSession{username: username, expiresAt: store.now().Add(30 * time.Minute)}
	store.mu.Unlock()
	return token, nil
}

// authenticate devuelve el usuario de una sesión válida.
func (store *authStore) authenticate(token string) (string, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	session, found := store.sessions[token]
	if !found || !store.now().Before(session.expiresAt) {
		delete(store.sessions, token)
		return "", errSessionNotFound
	}
	return session.username, nil
}

// logout revoca una sesión activa.
func (store *authStore) logout(token string) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.sessions[token]; !found {
		return errSessionNotFound
	}
	delete(store.sessions, token)
	return nil
}

// canonicalUsername unifica mayusculas y espacios exteriores.
func canonicalUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// validUsername acepta nombres breves con letras, digitos, guion y punto.
func validUsername(username string) bool {
	if len(username) < 3 || len(username) > 64 {
		return false
	}
	for _, char := range username {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' || char == '.' || char == '_') {
			return false
		}
	}
	return true
}
