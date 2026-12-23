// ES: Implementa flujos seguros de activacion de cuenta y reseteo de contrasena con tokens de un solo uso almacenados por hash SHA-256.
// EN: Implements secure account activation and password reset workflows using single-use tokens stored as SHA-256 hashes.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ES: TokenScope separa criptograficamente el proposito de cada token para impedir reutilizacion cruzada.
// EN: TokenScope cryptographically separates each token's purpose to prevent cross-flow token reuse.
type TokenScope string

// ES: Ambitos soportados para tokens de activacion inicial y recuperacion de contrasena.
// EN: Supported scopes for initial account activation and password recovery tokens.
const (
	ScopeActivation    TokenScope = "activation"
	ScopePasswordReset TokenScope = "password-reset"
)

// ES: Errores de dominio para tokens invalidos/expirados y usuarios inexistentes.
// EN: Domain errors for invalid/expired tokens and missing user accounts.
var (
	ErrInvalidOrExpiredToken = errors.New("invalid or expired token")
	ErrUserNotFound          = errors.New("user not found")
)

// ES: storedToken guarda unicamente el digest SHA-256 del token junto a su propietario, scope y expiracion.
// EN: storedToken stores only the token's SHA-256 digest alongside its owner, scope, and expiration time.
type storedToken struct {
	hash      [32]byte
	userID    string
	scope     TokenScope
	expiresAt time.Time
}

// ES: Account modela un usuario pendiente o activo y el hash de su credencial actual.
// EN: Account models a pending or active user and their current credential hash.
type Account struct {
	ID           string
	Email        string
	Activated    bool
	PasswordHash string
}

// ES: OutboxNotification captura el correo simulado enviado por el adaptador fake de notificaciones.
// EN: OutboxNotification captures the simulated email dispatched by the fake notification adapter.
type OutboxNotification struct {
	To             string
	Scope          TokenScope
	PlaintextToken string
}

// ES: TokenWorkflow coordina emision y consumo de tokens de un solo uso almacenando UNICAMENTE su hash SHA-256.
// EN: TokenWorkflow coordinates single-use token issuance and consumption while storing ONLY their SHA-256 hashes.
type TokenWorkflow struct {
	mu       sync.Mutex
	accounts map[string]*Account
	tokens   map[[32]byte]storedToken
	outbox   []OutboxNotification
	now      func() time.Time
}

// ES: NewTokenWorkflow crea el servicio con reloj inyectable para pruebas deterministas sin sleeps.
// EN: NewTokenWorkflow creates the workflow service with an injectable clock for deterministic tests without sleeps.
func NewTokenWorkflow(clock func() time.Time) *TokenWorkflow {
	if clock == nil {
		clock = time.Now
	}
	return &TokenWorkflow{
		accounts: make(map[string]*Account),
		tokens:   make(map[[32]byte]storedToken),
		now:      clock,
	}
}

// ES: RegisterPendingUser registra una cuenta inactiva (`Activated: false`) y dispara el token de activacion.
// EN: RegisterPendingUser registers an inactive account (`Activated: false`) and issues an activation token.
func (wf *TokenWorkflow) RegisterPendingUser(id, email, initialHash string) (string, error) {
	// ES: Persistir la cuenta pendiente bajo mutex y emitir un token de ScopeActivation por 24 horas.
	// EN: Persist the pending account under mutex and issue a 24-hour ScopeActivation token.
	wf.mu.Lock()
	wf.accounts[id] = &Account{ID: id, Email: email, Activated: false, PasswordHash: initialHash}
	wf.mu.Unlock()
	return wf.IssueToken(id, ScopeActivation, 24*time.Hour)
}

// ES: IssueToken genera 160 bits aleatorios en Base32, guarda solo SHA-256(plaintext) y envia plaintext al outbox fake.
// EN: IssueToken generates 160 random bits in Base32, stores only SHA-256(plaintext), and sends plaintext to the fake outbox.
func (wf *TokenWorkflow) IssueToken(userID string, scope TokenScope, ttl time.Duration) (string, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	// ES: Comprobar que el usuario exista y generar 20 bytes de entropia criptografica.
	// EN: Verify that the user exists and generate 20 bytes of cryptographic entropy.
	acc, ok := wf.accounts[userID]
	if !ok {
		return "", ErrUserNotFound
	}
	var randomBytes [20]byte
	if _, err := rand.Read(randomBytes[:]); err != nil {
		return "", err
	}
	plaintext := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(randomBytes[:])
	hash := sha256.Sum256([]byte(plaintext))

	// ES: Almacenar exclusivamente el hash SHA-256 en el servidor y encolar el texto plano en el outbox.
	// EN: Store exclusively the SHA-256 hash server-side and enqueue the plaintext token in the outbox.
	wf.tokens[hash] = storedToken{
		hash:      hash,
		userID:    userID,
		scope:     scope,
		expiresAt: wf.now().Add(ttl),
	}
	wf.outbox = append(wf.outbox, OutboxNotification{
		To:             acc.Email,
		Scope:          scope,
		PlaintextToken: plaintext,
	})
	return plaintext, nil
}

// ES: ActivateAccount valida un token de ScopeActivation, activa al usuario y purga todos sus tokens de activacion.
// EN: ActivateAccount validates a ScopeActivation token, activates the user, and purges all their activation tokens.
func (wf *TokenWorkflow) ActivateAccount(plaintext string) (*Account, error) {
	// ES: Consumir el token de activacion bajo bloqueo y devolver una copia inmutable de la cuenta activada.
	// EN: Consume the activation token under lock and return an immutable copy of the activated account.
	wf.mu.Lock()
	defer wf.mu.Unlock()

	acc, err := wf.consumeLocked(plaintext, ScopeActivation)
	if err != nil {
		return nil, err
	}
	acc.Activated = true
	return &Account{ID: acc.ID, Email: acc.Email, Activated: acc.Activated, PasswordHash: acc.PasswordHash}, nil
}

// ES: ResetPassword valida un token de ScopePasswordReset, actualiza la credencial y quema los tokens de reset del usuario.
// EN: ResetPassword validates a ScopePasswordReset token, updates the credential, and burns the user's reset tokens.
func (wf *TokenWorkflow) ResetPassword(plaintext, newPasswordHash string) error {
	// ES: Consumir el token en el ambito de reseteo y sustituir el hash de contrasena de la cuenta.
	// EN: Consume the token in the password-reset scope and replace the account's password hash.
	wf.mu.Lock()
	defer wf.mu.Unlock()

	acc, err := wf.consumeLocked(plaintext, ScopePasswordReset)
	if err != nil {
		return err
	}
	acc.PasswordHash = newPasswordHash
	return nil
}

// ES: consumeLocked verifica hash, scope y expiracion, eliminando todos los tokens del usuario en ese scope.
// EN: consumeLocked verifies hash, scope, and expiration while deleting all tokens for the user in that scope.
func (wf *TokenWorkflow) consumeLocked(plaintext string, expectedScope TokenScope) (*Account, error) {
	// ES: Calcular SHA-256 del token recibido y verificar coincidencia de ambito y vigencia temporal.
	// EN: Compute SHA-256 of the presented token and verify scope match and expiration timestamp.
	hash := sha256.Sum256([]byte(plaintext))
	tok, found := wf.tokens[hash]
	if !found || tok.scope != expectedScope || !wf.now().Before(tok.expiresAt) {
		if found && !wf.now().Before(tok.expiresAt) {
			delete(wf.tokens, hash)
		}
		return nil, ErrInvalidOrExpiredToken
	}
	acc, ok := wf.accounts[tok.userID]
	if !ok {
		return nil, ErrUserNotFound
	}

	// ES: Consumo de un solo uso: purga todos los tokens del mismo usuario y scope (Let's Go Further Cap. 12).
	// EN: Single-use consumption: purge all tokens for the same user and scope (Let's Go Further Ch. 12).
	for k, candidate := range wf.tokens {
		if candidate.userID == tok.userID && candidate.scope == expectedScope {
			delete(wf.tokens, k)
		}
	}
	return acc, nil
}

// ES: main ejecuta una demostracion local de registro pendiente y activacion con un token efimero.
// EN: main runs a local demonstration of pending user registration and single-use token activation.
func main() {
	// ES: Registrar una usuaria pendiente, activar su cuenta con el token emitido e imprimir el resumen.
	// EN: Register a pending user, activate her account with the issued token, and print the summary.
	wf := NewTokenWorkflow(time.Now)
	token, _ := wf.RegisterPendingUser("u-1", "ana@example.com", "pbkdf2:initial")
	acc, _ := wf.ActivateAccount(token)
	fmt.Printf("user=%s activated=%t outbox-count=%d\n", acc.Email, acc.Activated, len(wf.outbox))
}
