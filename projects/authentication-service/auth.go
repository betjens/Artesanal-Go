// ES: Dominio y almacén en memoria para contraseñas PBKDF2, tokens de activación y sesiones.
// EN: Domain logic and in-memory store for PBKDF2 passwords, activation tokens, and sessions.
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

// ES: passwordIterations define el costo de derivación PBKDF2-HMAC-SHA256 por contraseña.
// EN: passwordIterations defines the PBKDF2-HMAC-SHA256 derivation cost per password.
const passwordIterations = 100000

// ES: errUserExists indica que el nombre de usuario canónico ya fue registrado.
// EN: errUserExists indicates that the canonical username has already been registered.
var errUserExists = errors.New("user already exists")

// ES: errInvalidCredentials indica que el usuario no existe o la contraseña no coincide.
// EN: errInvalidCredentials indicates that the user does not exist or the password does not match.
var errInvalidCredentials = errors.New("invalid credentials")

// ES: errSessionNotFound indica que el token de sesión no existe o ya expiró.
// EN: errSessionNotFound indicates that the session token does not exist or has expired.
var errSessionNotFound = errors.New("session not found")

// ES: errInvalidActivationToken indica un token de activación ausente, reutilizado o vencido.
// EN: errInvalidActivationToken indicates a missing, reused, or expired activation token.
var errInvalidActivationToken = errors.New("invalid or expired activation token")

// ES: passwordRecord almacena sal, hash derivado y estado de activación del usuario.
// EN: passwordRecord stores the user's salt, derived hash, and activation state.
type passwordRecord struct {
	salt      []byte
	hash      []byte
	activated bool
}

// ES: authSession asocia un token activo con su usuario y marca de expiración.
// EN: authSession binds an active token to its username and expiration timestamp.
type authSession struct {
	username  string
	expiresAt time.Time
}

// ES: activationRecord vincula el hash de un token de activación con el usuario y su vencimiento.
// EN: activationRecord links an activation token hash to the target user and its expiration.
type activationRecord struct {
	username  string
	expiresAt time.Time
}

// ES: outboxMessage simula el mensaje de entrega asíncrona del token de activación.
// EN: outboxMessage simulates the asynchronous delivery message carrying the activation token.
type outboxMessage struct {
	Username  string
	Token     string
	ExpiresAt time.Time
}

// ES: authStore coordina usuarios, sesiones, tokens de activación y outbox bajo exclusión mutua.
// EN: authStore coordinates users, sessions, activation tokens, and outbox entries under mutual exclusion.
type authStore struct {
	mu          sync.Mutex
	users       map[string]passwordRecord
	sessions    map[string]authSession
	activations map[[32]byte]activationRecord
	outbox      []outboxMessage
	now         func() time.Time
}

// ES: newAuthStore crea un almacén vacío con reloj inyectable para pruebas deterministas.
// EN: newAuthStore creates an empty store with an injectable clock for deterministic tests.
func newAuthStore() *authStore {
	return &authStore{
		users:       make(map[string]passwordRecord),
		sessions:    make(map[string]authSession),
		activations: make(map[[32]byte]activationRecord),
		now:         time.Now,
	}
}

// ES: register valida y guarda un usuario descartando el token devuelto al llamador.
// EN: register validates and stores a user while discarding the returned token for the caller.
func (store *authStore) register(username, password string) error {
	_, err := store.registerWithToken(username, password)
	return err
}

// ES: registerWithToken registra al usuario, indexa solo el SHA-256 del token y publica en el outbox.
// EN: registerWithToken registers the user, indexes only the token SHA-256 digest, and appends to the outbox.
func (store *authStore) registerWithToken(username, password string) (string, error) {
	// ES: Normaliza el identificador y valida formato y longitud de credenciales.
	// EN: Normalize the identifier and validate credential format and length bounds.
	username = canonicalUsername(username)
	if !validUsername(username) || len(password) < 8 || len(password) > 1024 {
		return "", errors.New("username or password is invalid")
	}

	// ES: Genera sal aleatoria y deriva el hash de la contraseña con PBKDF2-SHA256.
	// EN: Generate a random salt and derive the password hash via PBKDF2-SHA256.
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, 32)
	if err != nil {
		return "", err
	}

	// ES: Emite un token opaco aleatorio y calcula su resumen SHA-256 para almacenamiento seguro.
	// EN: Issue a random opaque token and compute its SHA-256 digest for safe storage.
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return "", err
	}
	activationToken := base64.RawURLEncoding.EncodeToString(rawToken)
	tokenHash := sha256.Sum256([]byte(activationToken))

	// ES: Persiste atómicamente el usuario inactivo, el hash de activación (24h) y el evento en outbox.
	// EN: Atomically persist the inactive user, the 24h activation digest, and the outbox event.
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.users[username]; found {
		return "", errUserExists
	}
	expiresAt := store.now().Add(24 * time.Hour)
	store.users[username] = passwordRecord{salt: salt, hash: hash, activated: false}
	store.activations[tokenHash] = activationRecord{username: username, expiresAt: expiresAt}
	store.outbox = append(store.outbox, outboxMessage{
		Username:  username,
		Token:     activationToken,
		ExpiresAt: expiresAt,
	})
	return activationToken, nil
}

// ES: activate valida y quema un token de un solo uso marcando la cuenta asociada como activada.
// EN: activate validates and burns a single-use token, marking the associated account as activated.
func (store *authStore) activate(token string) (string, error) {
	// ES: Limpia espacios y calcula el hash SHA-256 para buscar sin exponer el token en claro.
	// EN: Trim whitespace and compute the SHA-256 digest to look up without storing plaintext tokens.
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errInvalidActivationToken
	}
	tokenHash := sha256.Sum256([]byte(token))

	// ES: Busca y elimina de inmediato el registro para garantizar semántica de un solo uso.
	// EN: Look up and immediately delete the record to enforce single-use token semantics.
	store.mu.Lock()
	defer store.mu.Unlock()
	record, found := store.activations[tokenHash]
	if !found {
		return "", errInvalidActivationToken
	}
	delete(store.activations, tokenHash)

	// ES: Verifica vigencia temporal y actualiza el indicador de activación del usuario.
	// EN: Check token expiration and update the user's activation flag.
	if !store.now().Before(record.expiresAt) {
		return "", errInvalidActivationToken
	}
	user, userFound := store.users[record.username]
	if !userFound {
		return "", errInvalidActivationToken
	}
	user.activated = true
	store.users[record.username] = user
	return record.username, nil
}

// ES: outboxMessages devuelve una copia defensiva de los mensajes emitidos en el outbox.
// EN: outboxMessages returns a defensive copy of the messages emitted to the outbox.
func (store *authStore) outboxMessages() []outboxMessage {
	// ES: Toma el cerrojo y clona la tajada para evitar carreras de datos en el llamador.
	// EN: Acquire the lock and clone the slice to prevent data races in the caller.
	store.mu.Lock()
	defer store.mu.Unlock()
	copied := make([]outboxMessage, len(store.outbox))
	copy(copied, store.outbox)
	return copied
}

// ES: login compara la contraseña en tiempo constante y crea una sesión temporal de 30 minutos.
// EN: login compares the password in constant time and creates a 30-minute temporary session.
func (store *authStore) login(username, password string) (string, error) {
	// ES: Recupera el registro del usuario normalizado liberando el cerrojo antes de PBKDF2.
	// EN: Fetch the normalized user record, releasing the lock prior to running PBKDF2.
	username = canonicalUsername(username)
	store.mu.Lock()
	record, found := store.users[username]
	store.mu.Unlock()
	if !found {
		return "", errInvalidCredentials
	}

	// ES: Recalcula la clave derivada y compara en tiempo constante contra el hash guardado.
	// EN: Recompute the derived key and compare in constant time against the stored hash.
	hash, err := pbkdf2.Key(sha256.New, password, record.salt, passwordIterations, len(record.hash))
	if err != nil || subtle.ConstantTimeCompare(hash, record.hash) != 1 {
		return "", errInvalidCredentials
	}

	// ES: Genera un token criptográficamente aleatorio y registra la sesión con TTL de 30 minutos.
	// EN: Generate a cryptographically random token and store the session with a 30-minute TTL.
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

// ES: authenticate devuelve el nombre de usuario asociado a una sesión vigente.
// EN: authenticate returns the username bound to an active non-expired session.
func (store *authStore) authenticate(token string) (string, error) {
	username, _, err := store.authenticateIdentity(token)
	return username, err
}

// ES: authenticateIdentity devuelve usuario y estado de activación para una sesión válida.
// EN: authenticateIdentity returns the username and activation status for a valid session.
func (store *authStore) authenticateIdentity(token string) (string, bool, error) {
	// ES: Valida existencia y expiración de la sesión purgando tokens vencidos al vuelo.
	// EN: Validate session existence and expiration, purging expired tokens on the fly.
	store.mu.Lock()
	defer store.mu.Unlock()
	session, found := store.sessions[token]
	if !found || !store.now().Before(session.expiresAt) {
		delete(store.sessions, token)
		return "", false, errSessionNotFound
	}

	// ES: Consulta el estado actual de activación del titular de la sesión.
	// EN: Look up the current activation state of the session owner.
	user := store.users[session.username]
	return session.username, user.activated, nil
}

// ES: logout revoca explícitamente un token de sesión activo.
// EN: logout explicitly revokes an active session token.
func (store *authStore) logout(token string) error {
	// ES: Comprueba que la sesión exista antes de eliminarla del mapa.
	// EN: Check that the session exists before deleting it from the map.
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.sessions[token]; !found {
		return errSessionNotFound
	}
	delete(store.sessions, token)
	return nil
}

// ES: canonicalUsername normaliza mayúsculas y recorta espacios exteriores del identificador.
// EN: canonicalUsername lowercases characters and trims outer whitespace from the identifier.
func canonicalUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// ES: validUsername acepta identificadores de 3 a 64 caracteres con letras, dígitos, guion, punto o guion bajo.
// EN: validUsername accepts 3-to-64-char identifiers containing letters, digits, hyphens, dots, or underscores.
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
