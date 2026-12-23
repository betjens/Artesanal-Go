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

// TokenScope separa criptograficamente el proposito de cada token para impedir reutilizacion cruzada.
type TokenScope string

const (
	ScopeActivation    TokenScope = "activation"
	ScopePasswordReset TokenScope = "password-reset"
)

var (
	ErrInvalidOrExpiredToken = errors.New("invalid or expired token")
	ErrUserNotFound          = errors.New("user not found")
)

type storedToken struct {
	hash      [32]byte
	userID    string
	scope     TokenScope
	expiresAt time.Time
}

// Account modela un usuario pendiente de activacion y su credencial actual.
type Account struct {
	ID           string
	Email        string
	Activated    bool
	PasswordHash string
}

// OutboxNotification captura el correo simulado enviado por el adaptador fake de email.
type OutboxNotification struct {
	To             string
	Scope          TokenScope
	PlaintextToken string
}

// TokenWorkflow coordina emision y consumo de tokens de un solo uso almacenando UNICAMENTE su hash SHA-256.
type TokenWorkflow struct {
	mu       sync.Mutex
	accounts map[string]*Account
	tokens   map[[32]byte]storedToken
	outbox   []OutboxNotification
	now      func() time.Time
}

// NewTokenWorkflow crea el servicio con reloj inyectable para pruebas deterministas sin sleeps.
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

// RegisterPendingUser registra una cuenta inactiva (`Activated: false`) y dispara el token de activacion.
func (wf *TokenWorkflow) RegisterPendingUser(id, email, initialHash string) (string, error) {
	wf.mu.Lock()
	wf.accounts[id] = &Account{ID: id, Email: email, Activated: false, PasswordHash: initialHash}
	wf.mu.Unlock()
	return wf.IssueToken(id, ScopeActivation, 24*time.Hour)
}

// IssueToken genera 160 bits aleatorios en Base32, guarda solo SHA-256(plaintext) y envia plaintext al outbox fake.
func (wf *TokenWorkflow) IssueToken(userID string, scope TokenScope, ttl time.Duration) (string, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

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

// ActivateAccount valida un token de ScopeActivation, activa al usuario y purga todos sus tokens de activacion.
func (wf *TokenWorkflow) ActivateAccount(plaintext string) (*Account, error) {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	acc, err := wf.consumeLocked(plaintext, ScopeActivation)
	if err != nil {
		return nil, err
	}
	acc.Activated = true
	return &Account{ID: acc.ID, Email: acc.Email, Activated: acc.Activated, PasswordHash: acc.PasswordHash}, nil
}

// ResetPassword valida un token de ScopePasswordReset, actualiza la credencial y quema los tokens de reset del usuario.
func (wf *TokenWorkflow) ResetPassword(plaintext, newPasswordHash string) error {
	wf.mu.Lock()
	defer wf.mu.Unlock()

	acc, err := wf.consumeLocked(plaintext, ScopePasswordReset)
	if err != nil {
		return err
	}
	acc.PasswordHash = newPasswordHash
	return nil
}

func (wf *TokenWorkflow) consumeLocked(plaintext string, expectedScope TokenScope) (*Account, error) {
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
	// Consumo de un solo uso: purga todos los tokens del mismo usuario y scope (Let's Go Further Cap. 12).
	for k, candidate := range wf.tokens {
		if candidate.userID == tok.userID && candidate.scope == expectedScope {
			delete(wf.tokens, k)
		}
	}
	return acc, nil
}

func main() {
	wf := NewTokenWorkflow(time.Now)
	token, _ := wf.RegisterPendingUser("u-1", "ana@example.com", "pbkdf2:initial")
	acc, _ := wf.ActivateAccount(token)
	fmt.Printf("user=%s activated=%t outbox-count=%d\n", acc.Email, acc.Activated, len(wf.outbox))
}
