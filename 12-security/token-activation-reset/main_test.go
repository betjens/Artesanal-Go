package main

import (
	"crypto/sha256"
	"errors"
	"testing"
	"time"
)

// TestActivationAndPasswordResetSingleUseScopeAndHashStorage verifica todas las invariantes de seguridad del token.
func TestActivationAndPasswordResetSingleUseScopeAndHashStorage(t *testing.T) {
	now := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	wf := NewTokenWorkflow(func() time.Time { return now })

	actToken, err := wf.RegisterPendingUser("u-42", "ada@example.com", "hash-v1")
	if err != nil || len(actToken) < 26 {
		t.Fatalf("RegisterPendingUser = (%q, %v)", actToken, err)
	}

	// 1. Verificar que el token en texto plano NO existe como clave directa: solo su SHA-256!
	expectedHash := sha256.Sum256([]byte(actToken))
	if _, ok := wf.tokens[expectedHash]; !ok {
		t.Fatal("expected SHA-256 hash of token to be stored, not plaintext")
	}

	// 2. Aislamiento por Scope: un token de activacion NO puede usarse para resetear la contraseña!
	if err := wf.ResetPassword(actToken, "hacked"); !errors.Is(err, ErrInvalidOrExpiredToken) {
		t.Fatalf("cross-scope misuse error = %v, want ErrInvalidOrExpiredToken", err)
	}

	// 3. Activacion exitosa y consumo estricto de un solo uso (reutilizarlo falla).
	acc, err := wf.ActivateAccount(actToken)
	if err != nil || !acc.Activated {
		t.Fatalf("ActivateAccount = (%+v, %v)", acc, err)
	}
	if _, err := wf.ActivateAccount(actToken); !errors.Is(err, ErrInvalidOrExpiredToken) {
		t.Fatalf("second use of single-use token error = %v, want ErrInvalidOrExpiredToken", err)
	}

	// 4. Expiracion determinista de password-reset (TTL 30m).
	resetTok, err := wf.IssueToken("u-42", ScopePasswordReset, 30*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(31 * time.Minute)
	if err := wf.ResetPassword(resetTok, "hash-v2"); !errors.Is(err, ErrInvalidOrExpiredToken) {
		t.Fatalf("expired reset token error = %v, want ErrInvalidOrExpiredToken", err)
	}

	// 5. Nuevo token vigente actualiza la credencial.
	freshTok, _ := wf.IssueToken("u-42", ScopePasswordReset, 30*time.Minute)
	if err := wf.ResetPassword(freshTok, "hash-v2"); err != nil {
		t.Fatalf("valid ResetPassword error: %v", err)
	}
	if wf.accounts["u-42"].PasswordHash != "hash-v2" {
		t.Fatalf("PasswordHash = %q, want hash-v2", wf.accounts["u-42"].PasswordHash)
	}
}
